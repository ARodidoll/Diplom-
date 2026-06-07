package deployment

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"diplom/backend/internal/github"
	"diplom/backend/internal/project"
)

type remoteDeployResult struct {
	URL       string
	ImageTag  string
	CommitSHA string
}

func deployToRemoteSSH(ctx context.Context, p project.Project, githubToken string, detectedPort int, nodeRunCommand string) (remoteDeployResult, error) {
	if p.RemoteHost == nil || strings.TrimSpace(*p.RemoteHost) == "" || p.RemoteUser == nil || strings.TrimSpace(*p.RemoteUser) == "" {
		return remoteDeployResult{}, fmt.Errorf("remote_target_not_configured")
	}

	owner, repoName, err := github.ParseGitHubRepoURL(p.RepoURL)
	if err != nil {
		return remoteDeployResult{}, err
	}

	port := 22
	if p.RemotePort != nil && *p.RemotePort > 0 {
		port = *p.RemotePort
	}

	appPort := detectedPort
	if appPort <= 0 {
		appPort = 8080
	}

	branch := "main"
	if p.DefaultBranch != nil && strings.TrimSpace(*p.DefaultBranch) != "" {
		branch = strings.TrimSpace(*p.DefaultBranch)
	}

	containerName := "app-" + strings.ToLower(strings.ReplaceAll(p.ID, "-", ""))
	homeDir := "/home/" + strings.TrimSpace(*p.RemoteUser)
	if strings.EqualFold(strings.TrimSpace(*p.RemoteUser), "root") {
		homeDir = "/root"
	}
	appDir := homeDir + "/diplom/apps/" + strings.ToLower(strings.ReplaceAll(p.ID, "-", ""))
	authRepoURL := fmt.Sprintf("https://oauth2:%s@github.com/%s/%s.git", githubToken, owner, repoName)
	authMethods, authType, err := buildSSHAuthMethods(p)
	if err != nil {
		return remoteDeployResult{}, err
	}

	addr := fmt.Sprintf("%s:%d", strings.TrimSpace(*p.RemoteHost), port)
	if err := ensureTCPReachable(addr, 8*time.Second); err != nil {
		return remoteDeployResult{}, fmt.Errorf("ssh_connect_failed: %w", err)
	}

	client, err := dialSSHWithRetry(ctx, addr, strings.TrimSpace(*p.RemoteUser), authMethods)
	if err != nil {
		return remoteDeployResult{}, fmt.Errorf("ssh_connect_failed: %s", formatSSHDialError(authType, err))
	}
	defer func() { _ = client.Close() }()

	sudoPassword := ""
	if p.RemotePassword != nil {
		sudoPassword = strings.TrimSpace(*p.RemotePassword)
	}

	nodeRunCommand = strings.TrimSpace(nodeRunCommand)

	script := strings.Join([]string{
		"set -e",
		"SUDO_PASS=" + shellQuote(sudoPassword),
		"NODE_RUN_CMD=" + shellQuote(nodeRunCommand),
		"ensure_cmd() { if command -v \"$1\" >/dev/null 2>&1; then return 0; fi; return 1; }",
		"run_priv() { if [ \"$(id -u)\" = \"0\" ]; then sh -lc \"$*\"; elif [ -n \"$SUDO_PASS\" ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S sh -lc \"$*\"; else sudo -n sh -lc \"$*\"; fi; }",
		"install_deps() {",
		"  if ensure_cmd git && ensure_cmd docker; then return 0; fi",
		"  if command -v apt-get >/dev/null 2>&1; then",
		"    run_priv 'apt-get update -y'",
		"    run_priv 'DEBIAN_FRONTEND=noninteractive apt-get install -y git ca-certificates curl gnupg lsb-release'",
		"    if ! ensure_cmd docker; then",
		"      run_priv 'install -m 0755 -d /etc/apt/keyrings'",
		"      run_priv 'curl -fsSL https://download.docker.com/linux/$(. /etc/os-release; echo $ID)/gpg | gpg --dearmor -o /etc/apt/keyrings/docker.gpg'",
		"      run_priv 'chmod a+r /etc/apt/keyrings/docker.gpg'",
		"      run_priv 'echo \"deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/$(. /etc/os-release; echo $ID) $(. /etc/os-release; echo ${VERSION_CODENAME:-stable}) stable\" > /etc/apt/sources.list.d/docker.list'",
		"      run_priv 'apt-get update -y'",
		"      run_priv 'DEBIAN_FRONTEND=noninteractive apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin'",
		"    fi",
		"  elif command -v dnf >/dev/null 2>&1; then",
		"    run_priv 'dnf install -y git docker'",
		"  elif command -v yum >/dev/null 2>&1; then",
		"    run_priv 'yum install -y git docker'",
		"  else",
		"    echo unsupported_package_manager >&2; exit 1",
		"  fi",
		"  run_priv 'systemctl enable docker || true'",
		"  run_priv 'systemctl start docker || true'",
		"}",
		"install_deps",
		"if docker info >/dev/null 2>&1; then DOCKER='docker'; elif [ -n \"$SUDO_PASS\" ]; then DOCKER='sudo -S docker'; elif sudo -n docker info >/dev/null 2>&1; then DOCKER='sudo -n docker'; else echo docker_permission_denied >&2; exit 1; fi",
		"mkdir -p " + shellQuote(appDir),
		"if [ -d " + shellQuote(appDir+"/.git") + " ]; then git -C " + shellQuote(appDir) + " fetch --all && git -C " + shellQuote(appDir) + " reset --hard " + shellQuote("origin/"+branch) + "; else rm -rf " + shellQuote(appDir) + " && git clone --branch " + shellQuote(branch) + " " + shellQuote(authRepoURL) + " " + shellQuote(appDir) + "; fi",
		"cd " + shellQuote(appDir),
		"if [ -f Dockerfile ] && [ -n \"$NODE_RUN_CMD\" ]; then",
		"  if [ \"$NODE_RUN_CMD\" = \"start\" ]; then sed -i 's/CMD \\[\"npm\", \"run\", \"serve\"\\]/CMD [\"npm\", \"start\"]/g; s/CMD \\[\"npm\", \"run\", \"dev\"\\]/CMD [\"npm\", \"start\"]/g; s/CMD \\[\"npm\", \"run\", \"preview\"\\]/CMD [\"npm\", \"start\"]/g' Dockerfile; fi",
		"  if [ \"$NODE_RUN_CMD\" = \"run serve\" ]; then sed -i 's/CMD \\[\"npm\", \"start\"\\]/CMD [\"npm\", \"run\", \"serve\"]/g; s/CMD \\[\"npm\", \"run\", \"dev\"\\]/CMD [\"npm\", \"run\", \"serve\"]/g; s/CMD \\[\"npm\", \"run\", \"preview\"\\]/CMD [\"npm\", \"run\", \"serve\"]/g' Dockerfile; fi",
		"  if [ \"$NODE_RUN_CMD\" = \"run dev\" ]; then sed -i 's/CMD \\[\"npm\", \"start\"\\]/CMD [\"npm\", \"run\", \"dev\"]/g; s/CMD \\[\"npm\", \"run\", \"serve\"\\]/CMD [\"npm\", \"run\", \"dev\"]/g; s/CMD \\[\"npm\", \"run\", \"preview\"\\]/CMD [\"npm\", \"run\", \"dev\"]/g' Dockerfile; fi",
		"  if [ \"$NODE_RUN_CMD\" = \"run preview\" ]; then sed -i 's/CMD \\[\"npm\", \"start\"\\]/CMD [\"npm\", \"run\", \"preview\"]/g; s/CMD \\[\"npm\", \"run\", \"serve\"\\]/CMD [\"npm\", \"run\", \"preview\"]/g; s/CMD \\[\"npm\", \"run\", \"dev\"\\]/CMD [\"npm\", \"run\", \"preview\"]/g' Dockerfile; fi",
		"fi",
		"if [ \"$DOCKER\" = \"sudo -S docker\" ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker build -t " + shellQuote(containerName+":latest") + " .; elif [ \"$DOCKER\" = \"sudo -n docker\" ]; then sudo -n docker build -t " + shellQuote(containerName+":latest") + " .; else docker build -t " + shellQuote(containerName+":latest") + " .; fi",
		"if [ \"$DOCKER\" = \"sudo -S docker\" ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker rm -f " + shellQuote(containerName) + " >/dev/null 2>&1 || true; elif [ \"$DOCKER\" = \"sudo -n docker\" ]; then sudo -n docker rm -f " + shellQuote(containerName) + " >/dev/null 2>&1 || true; else docker rm -f " + shellQuote(containerName) + " >/dev/null 2>&1 || true; fi",
		"if [ \"$DOCKER\" = \"sudo -S docker\" ]; then printf '%s\\n' \"$SUDO_PASS\" | sudo -S docker run -d --name " + shellQuote(containerName) + " --restart unless-stopped -p " + shellQuote(fmt.Sprintf("%d:%d", appPort, appPort)) + " " + shellQuote(containerName+":latest") + " >/dev/null; elif [ \"$DOCKER\" = \"sudo -n docker\" ]; then sudo -n docker run -d --name " + shellQuote(containerName) + " --restart unless-stopped -p " + shellQuote(fmt.Sprintf("%d:%d", appPort, appPort)) + " " + shellQuote(containerName+":latest") + " >/dev/null; else docker run -d --name " + shellQuote(containerName) + " --restart unless-stopped -p " + shellQuote(fmt.Sprintf("%d:%d", appPort, appPort)) + " " + shellQuote(containerName+":latest") + " >/dev/null; fi",
		"git -C " + shellQuote(appDir) + " rev-parse --short HEAD",
	}, "\n")

	commitSHA, err := runSSHCommand(ctx, client, "bash -lc "+shellQuote(script))
	if err != nil {
		return remoteDeployResult{}, err
	}
	commitSHA = extractCommitSHA(commitSHA)

	return remoteDeployResult{
		URL:       fmt.Sprintf("http://%s:%d", strings.TrimSpace(*p.RemoteHost), appPort),
		ImageTag:  containerName + ":latest",
		CommitSHA: commitSHA,
	}, nil
}

func buildSSHAuthMethods(p project.Project) ([]ssh.AuthMethod, string, error) {
	authType := strings.ToLower(strings.TrimSpace(p.RemoteAuthType))
	if authType == "" {
		authType = "password"
	}

	if authType == "private_key" {
		if p.RemotePrivateKey == nil || strings.TrimSpace(*p.RemotePrivateKey) == "" {
			return nil, authType, fmt.Errorf("remote_target_not_configured")
		}
		key := []byte(*p.RemotePrivateKey)
		if p.RemotePassphrase != nil && strings.TrimSpace(*p.RemotePassphrase) != "" {
			signer, err := ssh.ParsePrivateKeyWithPassphrase(key, []byte(*p.RemotePassphrase))
			if err != nil {
				return nil, authType, fmt.Errorf("ssh_private_key_invalid: %w", err)
			}
			return []ssh.AuthMethod{ssh.PublicKeys(signer)}, authType, nil
		}
		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, authType, fmt.Errorf("ssh_private_key_invalid: %w", err)
		}
		return []ssh.AuthMethod{ssh.PublicKeys(signer)}, authType, nil
	}

	if p.RemotePassword == nil || strings.TrimSpace(*p.RemotePassword) == "" {
		return nil, authType, fmt.Errorf("remote_target_not_configured")
	}
	password := strings.TrimSpace(*p.RemotePassword)
	kbi := ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		answers := make([]string, len(questions))
		for i := range questions {
			answers[i] = password
		}
		return answers, nil
	})
	return []ssh.AuthMethod{ssh.Password(password), kbi}, authType, nil
}

func ensureTCPReachable(addr string, timeout time.Duration) error {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return fmt.Errorf("tcp_connect_failed (%s): %w", addr, err)
	}
	_ = conn.Close()
	return nil
}

func dialSSHWithRetry(ctx context.Context, addr, user string, authMethods []ssh.AuthMethod) (*ssh.Client, error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		config := &ssh.ClientConfig{
			User:            user,
			Auth:            authMethods,
			HostKeyCallback: ssh.InsecureIgnoreHostKey(),
			Timeout:         20 * time.Second,
		}

		client, err := ssh.Dial("tcp", addr, config)
		if err == nil {
			return client, nil
		}
		lastErr = err

		if attempt == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * 1200 * time.Millisecond):
		}
	}

	return nil, lastErr
}

func formatSSHDialError(authType string, err error) string {
	if err == nil {
		return "unknown"
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "eof") {
		if authType == "password" {
			return "ssh handshake failed: EOF (server closed connection during auth; check PasswordAuthentication, AllowUsers/Match rules, and that user/password are valid)"
		}
		return "ssh handshake failed: EOF (server closed connection during key auth; verify key format, authorized_keys, and sshd auth policy)"
	}
	if strings.Contains(msg, "unable to authenticate") || strings.Contains(msg, "no supported methods remain") {
		return "ssh authentication failed (credentials rejected or auth method disabled on server)"
	}
	if strings.Contains(msg, "connection reset") || strings.Contains(msg, "timeout") {
		return "ssh network failure (connection reset/timeout; verify host reachability and SSH daemon state)"
	}
	return err.Error()
}

func runSSHCommand(ctx context.Context, client *ssh.Client, command string) (string, error) {
	type result struct {
		out string
		err error
	}

	resCh := make(chan result, 1)
	go func() {
		session, err := client.NewSession()
		if err != nil {
			resCh <- result{"", err}
			return
		}
		defer func() { _ = session.Close() }()
		out, err := session.CombinedOutput(command)
		resCh <- result{string(out), err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-resCh:
		if r.err != nil {
			return r.out, fmt.Errorf("%w: %s", r.err, r.out)
		}
		return r.out, nil
	}
}

func shellQuote(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "'\"'\"'") + "'"
}

func extractCommitSHA(out string) string {
	lines := strings.Split(out, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if isHex(line) && len(line) >= 7 && len(line) <= 64 {
			return line
		}
		if len(line) > 255 {
			return line[:255]
		}
		return line
	}
	return ""
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') && (r < 'A' || r > 'F') {
			return false
		}
	}
	return true
}
