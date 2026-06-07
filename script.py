import re

with open('frontend/src/pages/DashboardPage.tsx', 'r', encoding='utf-8') as f:
    text = f.read()

# Add states
states = '''  const [deployingProjectId, setDeployingProjectId] = useState<string|null>(null)

  // Deploy Target Settings
  const [deployMode, setDeployMode] = useState('local_k8s')
  const [remoteHost, setRemoteHost] = useState('')
  const [remotePort, setRemotePort] = useState('22')
  const [remoteUser, setRemoteUser] = useState('root')
  const [remotePassword, setRemotePassword] = useState('')
  const [savingSettings, setSavingSettings] = useState(false)
'''
text = re.sub(r'  const \[deployingProjectId, setDeployingProjectId\] = useState<string\|null>\(null\)', states, text)

# Add load settings on activeProject change
load_settings = '''    if (activeProject) {
      if (activeProject.deploy_mode) setDeployMode(activeProject.deploy_mode)
      if (activeProject.remote_host) setRemoteHost(activeProject.remote_host)
      if (activeProject.remote_port) setRemotePort(String(activeProject.remote_port))
      if (activeProject.remote_user) setRemoteUser(activeProject.remote_user)
      fetchProjectDetails(activeProject.id)
    }'''
text = re.sub(r'    if \(activeProject\) \{\n      fetchProjectDetails\(activeProject\.id\)\n    \}', load_settings, text)

# Add save settings func
save_settings = '''  const saveSettings = async () => {
    if (!activeProject) return
    setSavingSettings(true)
    try {
      await api.post(/api/projects//deploy-target, {
        deploy_mode: deployMode,
        remote_host: remoteHost,
        remote_port: parseInt(remotePort),
        remote_user: remoteUser,
        remote_password: remotePassword,
        remote_auth_type: "password"
      })
      fetchInitialData()
      alert('Settings saved. You can now deploy to remote SSH.')
    } catch (err) {
      console.error(err)
      alert('Error saving settings')
    } finally {
      setSavingSettings(false)
    }
  }

  const handleLogout = () => {'''
text = re.sub(r'  const handleLogout = \(\) => \{', save_settings, text)

# Update UI
ui_part_old = '''                        <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Deploy Target</label>
                        <select className="input" style={{width: '100%'}} defaultValue="local">
                          <option value="local">Local Kubernetes (minikube)</option>
                          <option value="remote" disabled>Remote Server (SSH)</option>
                        </select>
                      </div>
                      <div style={{flex: 1}}>
                        <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Health Check Path</label>
                        <input type="text" className="input" style={{width: '100%'}} defaultValue="/health" placeholder="/health" />
                      </div>
                    </div>
                    <div>
                      <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Docker Build Args</label>
                      <input type="text" className="input" style={{width: '100%'}} placeholder="e.g. NPM_TOKEN=xyz" />
                    </div>
                    
                    <div style={{borderTop: '1px solid rgba(255,255,255,0.1)', paddingTop: 20, marginTop: 10, display: 'flex', justifyContent: 'space-between', alignItems: 'center'}}>
                      <button className="btn btn-primary" style={{padding: '10px 24px'}}>Save Changes</button>'''

ui_part_new = '''                        <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Deploy Target</label>
                        <select className="input" style={{width: '100%'}} value={deployMode} onChange={(e) => setDeployMode(e.target.value)}>
                          <option value="local_k8s">Local Kubernetes (minikube)</option>
                          <option value="remote_ssh">Remote Server (SSH)</option>
                        </select>
                      </div>
                      <div style={{flex: 1}}>
                        <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Health Check Path</label>
                        <input type="text" className="input" style={{width: '100%'}} defaultValue="/health" placeholder="/health" />
                      </div>
                    </div>
                    
                    {deployMode === 'remote_ssh' && (
                      <div style={{background: 'var(--bg)', padding: 16, borderRadius: 8, border: '1px solid var(--border)', display: 'flex', flexDirection: 'column', gap: 16}}>
                        <div style={{fontWeight: 600, fontSize: 14, color: 'var(--text-strong)'}}>SSH Configuration</div>
                        <div style={{display: 'flex', gap: 16}}>
                          <div style={{flex: 2}}>
                            <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Host / IP</label>
                            <input type="text" className="input" style={{width: '100%'}} placeholder="192.168.1.100" value={remoteHost} onChange={(e) => setRemoteHost(e.target.value)} />
                          </div>
                          <div style={{flex: 1}}>
                            <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Port</label>
                            <input type="text" className="input" style={{width: '100%'}} placeholder="22" value={remotePort} onChange={(e) => setRemotePort(e.target.value)} />
                          </div>
                        </div>
                        <div style={{display: 'flex', gap: 16}}>
                          <div style={{flex: 1}}>
                            <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Username</label>
                            <input type="text" className="input" style={{width: '100%'}} placeholder="root" value={remoteUser} onChange={(e) => setRemoteUser(e.target.value)} />
                          </div>
                          <div style={{flex: 1}}>
                            <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Password</label>
                            <input type="password" className="input" style={{width: '100%'}} placeholder="Leave empty if unchanged" value={remotePassword} onChange={(e) => setRemotePassword(e.target.value)} />
                          </div>
                        </div>
                      </div>
                    )}
                    
                    <div style={{borderTop: '1px solid rgba(255,255,255,0.1)', paddingTop: 20, marginTop: 10, display: 'flex', justifyContent: 'space-between', alignItems: 'center'}}>
                      <button className="btn btn-primary" onClick={saveSettings} disabled={savingSettings} style={{padding: '10px 24px', opacity: savingSettings ? 0.7 : 1}}>{savingSettings ? 'Saving...' : 'Save Settings'}</button>'''

text = text.replace(ui_part_old, ui_part_new)

# Fix dashboard target text display
replace_target = '''<div className="rs-row"><span className="rs-label">Deploy Target</span><span className="rs-val-badge" style={{color: '#93C5FD', borderColor: 'rgba(147,197,253,0.3)', background: 'rgba(147,197,253,0.1)'}}>
                       {activeProject.deploy_mode === 'remote_ssh' ? 'Remote SSH' : 'Local K8s'}
                    </span></div>'''

text = re.sub(r'<div className="rs-row"><span className="rs-label">Deploy Target</span><span className="rs-val-badge"[^>]+>\s*Local K8s\s*</span></div>', replace_target, text)


with open('frontend/src/pages/DashboardPage.tsx', 'w', encoding='utf-8') as f:
    f.write(text)
