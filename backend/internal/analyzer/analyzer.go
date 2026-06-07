package analyzer

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var ErrUnsupportedLanguage = errors.New("unsupported language")

const (
	LanguageNode    = "Node.js"
	LanguagePython  = "Python"
	LanguageGo      = "Go"
	LanguageJava    = "Java"
	LanguagePHP     = "PHP"
	ProjectFrontend = "frontend"
	ProjectBackend  = "backend"
	ProjectWorker   = "worker"
	ProjectUnknown  = "unknown"
)

type AnalysisResult struct {
	Language      string `json:"language"`
	ProjectType   string `json:"project_type"`
	Port          int    `json:"port"`
	HasDockerfile bool   `json:"has_dockerfile"`
	Entrypoint    string `json:"entrypoint"`
	AppDir        string `json:"app_dir,omitempty"`
}

type Analyzer struct{}

func New() *Analyzer {
	return &Analyzer{}
}

func (a *Analyzer) Analyze(repoPath string) (AnalysisResult, error) {
	return a.AnalyzeWithPreferredAppDir(repoPath, "")
}

func (a *Analyzer) AnalyzeWithPreferredAppDir(repoPath, preferredAppDir string) (AnalysisResult, error) {
	if repoPath == "" {
		return AnalysisResult{}, errors.New("repo path is required")
	}

	if isEmptyRepo(repoPath) {
		return AnalysisResult{}, errors.New("empty repository")
	}

	appDir, language := detectProjectRootAndLanguage(repoPath)
	if preferredAppDir != "" {
		if dir, lang, ok := detectLanguageInPreferredDir(repoPath, preferredAppDir); ok {
			appDir = dir
			language = lang
		}
	}
	if language == "" {
		return AnalysisResult{}, ErrUnsupportedLanguage
	}

	projectType := detectProjectType(repoPath, appDir, language)
	hasDockerfile := fileExists(filepath.Join(repoPath, "Dockerfile"))
	port := detectPort(repoPath, appDir, language, projectType, hasDockerfile)
	entrypoint := detectEntrypoint(repoPath, appDir, language, projectType, port)

	return AnalysisResult{
		Language:      language,
		ProjectType:   projectType,
		Port:          port,
		HasDockerfile: hasDockerfile,
		Entrypoint:    entrypoint,
		AppDir:        appDir,
	}, nil
}

func detectLanguageInPreferredDir(repoPath, preferred string) (string, string, bool) {
	clean := filepath.ToSlash(strings.TrimSpace(preferred))
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.Trim(clean, "/")
	if clean == "" {
		return ".", "", false
	}
	if strings.Contains(clean, "..") {
		return ".", "", false
	}

	absDir := repoPath
	for _, p := range strings.Split(clean, "/") {
		if p == "" || p == "." {
			continue
		}
		absDir = filepath.Join(absDir, p)
	}

	stat, err := os.Stat(absDir)
	if err != nil || !stat.IsDir() {
		return ".", "", false
	}

	switch {
	case fileExists(filepath.Join(absDir, "package.json")):
		return clean, LanguageNode, true
	case fileExists(filepath.Join(absDir, "requirements.txt")):
		return clean, LanguagePython, true
	case fileExists(filepath.Join(absDir, "go.mod")):
		return clean, LanguageGo, true
	case fileExists(filepath.Join(absDir, "pom.xml")):
		return clean, LanguageJava, true
	case fileExists(filepath.Join(absDir, "composer.json")):
		return clean, LanguagePHP, true
	default:
		return clean, "", false
	}
}

func detectProjectRootAndLanguage(repoPath string) (string, string) {
	type candidate struct {
		absPath string
		relPath string
		lang    string
		depth   int
		score   int
	}

	manifestLang := map[string]string{
		"package.json":     LanguageNode,
		"requirements.txt": LanguagePython,
		"go.mod":           LanguageGo,
		"pom.xml":          LanguageJava,
		"composer.json":    LanguagePHP,
	}

	candidates := make([]candidate, 0, 16)

	_ = filepath.WalkDir(repoPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if name == ".git" || name == "node_modules" || name == "dist" || name == "build" || name == "target" || name == ".venv" || name == "venv" {
				return filepath.SkipDir
			}
			return nil
		}

		lang, ok := manifestLang[strings.ToLower(d.Name())]
		if !ok {
			return nil
		}

		dir := filepath.Dir(path)
		rel, relErr := filepath.Rel(repoPath, dir)
		if relErr != nil {
			rel = "."
		}
		depth := 0
		if rel != "." {
			depth = strings.Count(filepath.ToSlash(rel), "/") + 1
		}

		score := scoreCandidate(repoPath, dir, rel, lang, depth)
		candidates = append(candidates, candidate{absPath: dir, relPath: rel, lang: lang, depth: depth, score: score})
		return nil
	})

	if len(candidates) == 0 {
		return "", ""
	}

	best := candidates[0]
	for _, c := range candidates[1:] {
		if c.score > best.score {
			best = c
			continue
		}
		if c.score == best.score && c.depth < best.depth {
			best = c
		}
	}

	rel, err := filepath.Rel(repoPath, best.absPath)
	if err != nil || rel == "" {
		rel = "."
	}
	return filepath.ToSlash(rel), best.lang
}

func scoreCandidate(repoPath, absDir, relDir, lang string, depth int) int {
	base := 100 - (depth * 3)
	if relDir == "." {
		base += 10
	}

	if lang != LanguageNode {
		return base
	}

	return base + scoreNodeCandidate(absDir, relDir)
}

func scoreNodeCandidate(absDir, relDir string) int {
	score := 0
	relLower := strings.ToLower(filepath.ToSlash(relDir))

	for _, hint := range []string{"frontend", "client", "web", "ui", "app"} {
		if strings.Contains(relLower, hint) {
			score += 18
			break
		}
	}

	for _, hint := range []string{"example", "examples", "sample", "samples", "demo", "docs", "test", "tests"} {
		if strings.Contains(relLower, hint) {
			score -= 20
			break
		}
	}

	b := readFileSafe(filepath.Join(absDir, "package.json"))
	if strings.TrimSpace(b) == "" {
		return score
	}

	var pkg struct {
		Scripts         map[string]string `json:"scripts"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal([]byte(b), &pkg); err != nil {
		return score
	}

	hasScript := func(name string) bool {
		return strings.TrimSpace(pkg.Scripts[name]) != ""
	}

	if hasScript("build") {
		score += 16
	}
	if hasScript("preview") {
		score += 14
	}
	if hasScript("dev") {
		score += 12
	}
	if hasScript("start") {
		score += 10
	}

	if hasNodeDep(pkg.Dependencies, pkg.DevDependencies, "vue", "vite", "nuxt", "react", "next") {
		score += 30
	}
	if hasNodeDep(pkg.Dependencies, pkg.DevDependencies, "express", "koa", "fastify", "nest") {
		score += 16
	}

	if len(pkg.Scripts) == 0 {
		score -= 10
	}

	return score
}

func hasNodeDep(deps map[string]string, devDeps map[string]string, names ...string) bool {
	for _, n := range names {
		if _, ok := deps[n]; ok {
			return true
		}
		if _, ok := devDeps[n]; ok {
			return true
		}
	}
	return false
}

func detectProjectType(repoPath, appDir, language string) string {
	root := joinAppRoot(repoPath, appDir)
	if language == LanguageNode {
		pkg := strings.ToLower(readFileSafe(filepath.Join(root, "package.json")))
		if strings.Contains(pkg, `"react"`) || strings.Contains(pkg, `"vue"`) || strings.Contains(pkg, `"vite"`) || strings.Contains(pkg, `"nuxt"`) {
			return ProjectFrontend
		}
		if strings.Contains(pkg, `"express"`) {
			return ProjectBackend
		}
	}

	if hasFileNamed(root, "main.go") {
		return ProjectBackend
	}

	req := strings.ToLower(readFileSafe(filepath.Join(root, "requirements.txt")))
	if strings.Contains(req, "celery") {
		return ProjectWorker
	}

	return ProjectUnknown
}

func detectPort(repoPath, appDir, language, projectType string, hasDockerfile bool) int {
	root := joinAppRoot(repoPath, appDir)
	if hasDockerfile {
		if p, ok := parseExposedPort(filepath.Join(repoPath, "Dockerfile")); ok {
			return p
		}
	}

	if language == LanguageNode {
		if hasProcessEnvPort(root) {
			return 3000
		}
		pkgLower := strings.ToLower(readFileSafe(filepath.Join(root, "package.json")))
		if strings.Contains(pkgLower, `"vite"`) {
			return 5173
		}
	}

	switch projectType {
	case ProjectBackend:
		return 8080
	case ProjectFrontend:
		if language == LanguageNode {
			return 5173
		}
		return 3000
	default:
		return 8080
	}
}

func detectEntrypoint(repoPath, appDir, language, projectType string, port int) string {
	root := joinAppRoot(repoPath, appDir)
	switch language {
	case LanguageNode:
		return detectNodeEntrypoint(root, appDir, projectType, port)
	case LanguagePython:
		for _, candidate := range []string{"main.py", "app.py", "run.py", "server.py"} {
			if fileExists(filepath.Join(root, candidate)) {
				return "python " + candidate
			}
		}

		entries, err := os.ReadDir(root)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				name := strings.ToLower(e.Name())
				if strings.HasSuffix(name, ".py") {
					return "python " + e.Name()
				}
			}
		}

		return "python main.py"
	case LanguageGo:
		return "./app"
	case LanguageJava:
		return "java -jar app.jar"
	default:
		return ""
	}
}

func detectNodeEntrypoint(appRoot, appDir, projectType string, port int) string {
	packageJSONPath := filepath.Join(appRoot, "package.json")
	b, err := os.ReadFile(packageJSONPath)
	if err != nil {
		return "npm start"
	}

	var parsed struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(b, &parsed); err != nil {
		return "npm start"
	}

	prefix := "npm"
	if strings.TrimSpace(appDir) != "" && strings.TrimSpace(appDir) != "." {
		prefix = "npm --prefix '" + strings.TrimSpace(appDir) + "'"
	}

	has := func(name string) bool {
		return strings.TrimSpace(parsed.Scripts[name]) != ""
	}

	if projectType == ProjectFrontend {
		if has("preview") {
			return fmt.Sprintf("%s run preview -- --host 0.0.0.0 --port %d", prefix, port)
		}
		if has("serve") {
			return prefix + " run serve"
		}
		if has("dev") {
			return fmt.Sprintf("%s run dev -- --host 0.0.0.0 --port %d", prefix, port)
		}
		if has("start") {
			return prefix + " start"
		}
		return prefix + " run dev"
	}

	if has("start") {
		return prefix + " start"
	}
	if has("serve") {
		return prefix + " run serve"
	}
	if has("dev") {
		return prefix + " run dev"
	}
	if has("preview") {
		return fmt.Sprintf("%s run preview -- --host 0.0.0.0 --port %d", prefix, port)
	}

	return prefix + " start"
}

func joinAppRoot(repoPath, appDir string) string {
	if strings.TrimSpace(appDir) == "" || strings.TrimSpace(appDir) == "." {
		return repoPath
	}
	parts := strings.Split(filepath.ToSlash(appDir), "/")
	full := repoPath
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		full = filepath.Join(full, p)
	}
	return full
}

func parseExposedPort(path string) (int, bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer func() { _ = f.Close() }()

	re := regexp.MustCompile(`(?i)^\s*EXPOSE\s+([0-9]{2,5})`)
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		m := re.FindStringSubmatch(line)
		if len(m) == 2 {
			p, err := strconv.Atoi(m[1])
			if err == nil {
				return p, true
			}
		}
	}
	return 0, false
}

func hasProcessEnvPort(repoPath string) bool {
	var found bool
	_ = filepath.WalkDir(repoPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if name == "node_modules" || name == ".git" || name == "dist" || name == "build" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext != ".js" && ext != ".ts" && ext != ".mjs" && ext != ".cjs" {
			return nil
		}
		content := strings.ToLower(readFileSafe(path))
		if strings.Contains(content, "process.env.port") {
			found = true
		}
		return nil
	})
	return found
}

func hasFileNamed(root, filename string) bool {
	var found bool
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(d.Name(), filename) {
			found = true
		}
		return nil
	})
	return found
}

func isEmptyRepo(path string) bool {
	entries, err := os.ReadDir(path)
	if err != nil {
		return true
	}
	count := 0
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		count++
	}
	return count == 0
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func readFileSafe(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if len(b) > 2_000_000 {
		return string(b[:2_000_000])
	}
	return string(b)
}

func (r AnalysisResult) String() string {
	return fmt.Sprintf("language=%s type=%s port=%d has_dockerfile=%t", r.Language, r.ProjectType, r.Port, r.HasDockerfile)
}
