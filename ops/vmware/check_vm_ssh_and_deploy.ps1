param(
  [string]$HostIp = "10.10.140.84",
  [int]$Port = 22,
  [string]$User = "deployer",
  [string]$KeyPath = ".\\.tmp\\vm_ssh_key"
)

Write-Host "Checking TCP connectivity..."
Test-NetConnection $HostIp -Port $Port | Select-Object ComputerName,RemotePort,TcpTestSucceeded

Write-Host "Checking SSH login..."
ssh -o StrictHostKeyChecking=no -o IdentitiesOnly=yes -i $KeyPath -p $Port "$User@$HostIp" "echo SSH_OK; whoami; hostname"

Write-Host "Starting test app on VM..."
ssh -o StrictHostKeyChecking=no -o IdentitiesOnly=yes -i $KeyPath -p $Port "$User@$HostIp" "mkdir -p ~/deploy-check; echo '<h1>VM deploy OK</h1>' > ~/deploy-check/index.html; nohup python3 -m http.server 8090 -d ~/deploy-check >/tmp/deploy-check.log 2>&1 & disown; sleep 1; ss -tlnp | grep 8090 || true"

Write-Host "Checking test app from host..."
Invoke-WebRequest -UseBasicParsing "http://$HostIp`:8090" | Select-Object -ExpandProperty Content
