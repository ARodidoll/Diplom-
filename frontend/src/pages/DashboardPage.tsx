import { useEffect, useState } from 'react'
import { api } from '../lib/api'

const RepoIcon = () => (
  <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    <path d="M3 7.8A1.8 1.8 0 0 1 4.8 6h5l1.4 1.8H19.2A1.8 1.8 0 0 1 21 9.6v8.6A1.8 1.8 0 0 1 19.2 20H4.8A1.8 1.8 0 0 1 3 18.2z"/>
  </svg>
)

export function DashboardPage() {
  const [me, setMe] = useState<any>(null)
  const [projects, setProjects] = useState<any[]>([])
  const [activeProject, setActiveProject] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  
  const [runtimeByProject, setRuntimeByProject] = useState<any>({})
  const [metricsByProject, setMetricsByProject] = useState<any>({})
  const [deploymentsByProject, setDeploymentsByProject] = useState<any>({})
  const [logsData, setLogsData] = useState<any>({})
  const [repoFiles, setRepoFiles] = useState<any>({})

  // File viewer state
  const [selectedFilePath, setSelectedFilePath] = useState<string|null>(null)
  const [fileContent, setFileContent] = useState<string>('')
  const [fileBrowserPath, setFileBrowserPath] = useState<string>('')
  const [filesLoading, setFilesLoading] = useState(false)
  const [filesError, setFilesError] = useState<string>('')

  const [activeSection, setActiveSection] = useState<'dashboard'|'deployments'|'logs'|'files'|'settings'>('dashboard')
  const [isDarkTheme, setIsDarkTheme] = useState(() => {
    const saved = localStorage.getItem('deploify-theme')
    if (saved === 'light') return false
    if (saved === 'dark') return true
    return true
  })
  useEffect(() => {
    const theme = isDarkTheme ? 'dark' : 'light'
    localStorage.setItem('deploify-theme', theme)
    if (isDarkTheme) document.documentElement.classList.remove('light')
    else document.documentElement.classList.add('light')
  }, [isDarkTheme])
  
  const [isModalOpen, setIsModalOpen] = useState(false)
  const [reposLoading, setReposLoading] = useState(false)
  const [repoQuery, setRepoQuery] = useState('')
  const [githubRepos, setGithubRepos] = useState<any[]>([])
  const [selectedRepo, setSelectedRepo] = useState<any>(null)
  const [addingRepo, setAddingRepo] = useState(false)
  const [repoLoadError, setRepoLoadError] = useState('')

  const [analyzingProjectId, setAnalyzingProjectId] = useState<string|null>(null)
  const [deployingProjectId, setDeployingProjectId] = useState<string|null>(null)
  const [rollingBackId, setRollingBackId] = useState<string|null>(null)
  const [analysisResultByProject, setAnalysisResultByProject] = useState<any>({})

  // Deploy Target Settings
  const [deployMode, setDeployMode] = useState('local_k8s')
  const [remoteHost, setRemoteHost] = useState('')
  const [remotePort, setRemotePort] = useState('22')
  const [remoteUser, setRemoteUser] = useState('root')
  const [remotePassword, setRemotePassword] = useState('')
  const [savingSettings, setSavingSettings] = useState(false)

  useEffect(() => {
    fetchInitialData()
    const interval = setInterval(() => {
      fetchProjectsBackground()
    }, 5000)
    return () => clearInterval(interval)
  }, [])

  useEffect(() => {
    const projectID = activeProject?.id
    if (!projectID) return

    void fetchProjectDetailsBackground(projectID)
    const interval = setInterval(() => {
      void fetchProjectDetailsBackground(projectID)
    }, 4000)

    return () => clearInterval(interval)
  }, [activeProject?.id])

  useEffect(() => {
    if (activeProject) {
      if (activeProject.deploy_mode) setDeployMode(activeProject.deploy_mode)
      if (activeProject.remote_host) setRemoteHost(activeProject.remote_host)
      if (activeProject.remote_port) setRemotePort(String(activeProject.remote_port))
      if (activeProject.remote_user) setRemoteUser(activeProject.remote_user)
      setFileBrowserPath('')
      setSelectedFilePath(null)
      setFileContent('')
      fetchProjectDetails(activeProject.id)
    }
  }, [activeProject])

  const fetchInitialData = async () => {
    try {
      const uRes = await api.get('/api/me')
      setMe(uRes.data)
      const pRes = await api.get('/api/projects')
      const projs = pRes.data || []
      setProjects(projs)
      if (projs.length > 0 && !activeProject) {
        setActiveProject(projs[0])
      }
    } catch (e: any) {
      if (e.response?.status === 401) {
        window.location.href = '/login'
        return
      }
      console.error(e)
    } finally {
      setLoading(false)
    }
  }

  const fetchProjectsBackground = async () => {
    try {
      const pRes = await api.get('/api/projects')
      setProjects(pRes.data || [])
    } catch (e) {
      // Background retry silent
    }
  }

  const fetchProjectDetailsBackground = async (id: string) => {
    try {
      const [rt, , mt, deps] = await Promise.allSettled([
        api.get(`/api/projects/${id}/runtime`),
        api.get(`/api/projects/${id}/health`),
        api.get(`/api/projects/${id}/metrics`),
        api.get(`/api/projects/${id}/deployments`)
      ])
      
      if (rt.status === 'fulfilled' && rt.value.data) {
        setRuntimeByProject((p: any) => ({...p, [id]: rt.value.data}))
      }
      if (mt.status === 'fulfilled' && mt.value.data) {
        setMetricsByProject((p: any) => ({...p, [id]: mt.value.data}))
      }
      if (deps.status === 'fulfilled' && deps.value.data) {
        setDeploymentsByProject((p: any) => ({...p, [id]: deps.value.data}))
      }

      // Fast logs
      const lg = await api.get(`/api/projects/${id}/logs`)
      if (lg.data) {
        setLogsData((p: any) => ({
          ...p,
          [id]: {
            text: lg.data.logs || '',
            note: lg.data.note || '',
          },
        }))
      }
    } catch (e) {
      // background silent
    }
  }

  const fetchProjectDetails = async (id: string) => {
    await fetchProjectDetailsBackground(id)
    fetchFiles(id, '')
  }

  const fetchFiles = async (id: string, path = '') => {
    setFilesLoading(true)
    setFilesError('')
    try {
      const res = await api.get(`/api/projects/${id}/files`, {
        params: path ? { path } : {},
      })
      setRepoFiles((p: any) => ({...p, [id]: res.data?.items || []}))
      setFileBrowserPath(path)
    } catch (e: any) {
      console.error(e)
      const apiErr = e?.response?.data?.error
      if (apiErr === 'empty_repository') {
        setFilesError('Repository is empty. Push at least one commit to analyze files.')
      } else if (apiErr === 'github_api_failed') {
        setFilesError('Cannot read files from GitHub for this repository now.')
      } else {
        setFilesError('Failed to load repository files')
      }
    } finally {
      setFilesLoading(false)
    }
  }

  const openFile = async (projectID: string, filePath: string) => {
    setSelectedFilePath(filePath)
    setFileContent('Loading...')
    setActiveSection('files')
    try {
      const res = await api.get(`/api/projects/${projectID}/file`, {
        params: { path: filePath },
      })
      setFileContent(res.data?.content || '')
    } catch (e) {
      console.error(e)
      setFileContent('Failed to load file contents.')
    }
  }

  const openAddProject = async () => {
    setIsModalOpen(true)
    setRepoQuery('')
    setSelectedRepo(null)
    setRepoLoadError('')
    setReposLoading(true)
    try {
      const res = await api.get('/api/github/repos')
      setGithubRepos(res.data || [])
    } catch (e) {
      console.error(e)
      setGithubRepos([])
      setRepoLoadError('Cannot load GitHub repositories. Re-login to GitHub and try again.')
    } finally {
      setReposLoading(false)
    }
  }

  const addProject = async () => {
    if (!selectedRepo) return
    setAddingRepo(true)
    try {
      await api.post('/api/projects', {
        repo_name: selectedRepo.full_name || selectedRepo.name,
        repo_url: selectedRepo.clone_url || selectedRepo.repo_url || selectedRepo.html_url,
        default_branch: selectedRepo.default_branch,
      })
      setIsModalOpen(false)
      fetchInitialData()
    } catch (e) {
      console.error(e)
      alert('Failed to add project. Check GitHub access and try again.')
    } finally {
      setAddingRepo(false)
    }
  }

  const analyzeProject = async (id: string) => {
    setAnalyzingProjectId(id)
    try {
      const res = await api.post(`/api/projects/${id}/analyze`)
      setAnalysisResultByProject((prev: any) => ({ ...prev, [id]: res.data || {} }))
      fetchInitialData()
    } catch (e: any) {
      console.error(e)
      const apiErr = e?.response?.data?.error
      if (apiErr === 'empty_repository') {
        alert('Repository is empty. Add files and commit to GitHub first, then run Analyze.')
      } else if (apiErr === 'private_repo_no_access') {
        alert('No access to private repository. Re-login with GitHub and check permissions.')
      } else {
        alert('Analyze failed. Open backend logs for details.')
      }
    } finally {
      setAnalyzingProjectId(null)
    }
  }

  const deployProject = async (id: string) => {
    setDeployingProjectId(id)
    try {
      await api.post(`/api/projects/${id}/deploy`)
      // Refresh deployments quickly
      fetchProjectDetailsBackground(id)
    } catch (e: any) {
      console.error(e)
      const apiErr = e?.response?.data?.error
      const details = e?.response?.data?.details
      if (apiErr === 'remote_deploy_failed') {
        alert(`Remote deploy failed: ${details || 'service URL is unreachable after start'}`)
      } else {
        alert('Deploy failed. Check backend logs for details.')
      }
    } finally {
      setDeployingProjectId(null)
    }
  }

  const rollbackDeployment = async (deploymentId: string) => {
    if (!deploymentId) return
    setRollingBackId(deploymentId)
    try {
      await api.post(`/api/deployments/${deploymentId}/rollback`)
      fetchProjectDetailsBackground(activeProject!.id)
    } catch (e: any) {
      console.error(e)
      alert('Rollback failed: ' + (e?.response?.data?.details || e?.response?.data?.error || 'unknown error'))
    } finally {
      setRollingBackId(null)
    }
  }

  const saveSettings = async () => {
    if (!activeProject) return
    setSavingSettings(true)
    try {
      await api.post(`/api/projects/${activeProject.id}/deploy-target`, {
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

  const filteredRepos = githubRepos.filter(r => 
    r.full_name?.toLowerCase().includes(repoQuery.toLowerCase())
  )

  if (loading) return <div className="spin-page"><div className="spinner" /></div>

  const deps = activeProject ? (deploymentsByProject[activeProject.id] || []) : []
  const metrics = activeProject ? metricsByProject[activeProject.id] : null
  const runtime = activeProject ? runtimeByProject[activeProject.id] : null
  const isRemoteProject = activeProject?.deploy_mode === 'remote_ssh'
  const logsEntry = activeProject ? logsData[activeProject.id] : null
  const logsText = typeof logsEntry === 'string' ? logsEntry : logsEntry?.text || ''
  const logsNote = typeof logsEntry === 'object' ? logsEntry?.note : ''
  const filesForActive = activeProject
    ? [...(repoFiles[activeProject.id] || [])].sort((a: any, b: any) => {
        if (a.type !== b.type) return a.type === 'dir' ? -1 : 1
        return (a.name || '').localeCompare(b.name || '')
      })
    : []
  const lastAnalysisResult = activeProject ? analysisResultByProject[activeProject.id] : null
  const stripAnsi = (text: string) => text.replace(/\u001b\[[0-9;?]*[ -/]*[@-~]/g, '').replace(/\r/g, '')

  return (
    <div className="dashboard-layout">
      <aside className="sidebar">
        <div className="sidebar-header">
          <div className="logo-icon" style={{display: 'flex', alignItems: 'center', justifyContent: 'center', background: 'transparent', boxShadow: 'none'}}>
            <img
              src={isDarkTheme ? '/brand/2.png' : '/brand/1.png'}
              alt="Deploify"
              width={40}
              height={40}
              style={{display: 'block', width: 40, height: 40, objectFit: 'contain'}}
            />
          </div>
          <div className="logo-text">Deploify</div>
        </div>
        <button className="btn" style={{margin: '20px 20px 0', padding: '10px 16px', backgroundColor: 'var(--bg-card)', border: '1px solid var(--border)', borderRadius: 8, display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 8, color: 'var(--text-primary)', cursor: 'pointer', fontWeight: 500, transition: 'all 0.2s'}} onClick={() => void openAddProject()}>
            <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="10"></circle><line x1="12" y1="8" x2="12" y2="16"></line><line x1="8" y1="12" x2="16" y2="12"></line></svg>
            Add Project
          </button>
        <div className="sidebar-section">
          <div className="sidebar-label">PROJECTS</div>
          {projects.map((p) => {
            const state = runtimeByProject[p.id]?.state?.toLowerCase() || 'unknown'
            const isActive = activeProject?.id === p.id
            return (
              <button key={p.id} className={`nav-item ${isActive ? 'active' : ''}`} onClick={() => setActiveProject(p)}>
                <div className="nav-item-left"><span style={{display:'inline-flex', opacity: 0.8}}><RepoIcon /></span><span title={p.repo_name}>{p.repo_name}</span></div>
                <div className={`status-dot ${state === 'running' ? 'success' : state === 'stopped' ? 'danger' : state === 'unknown' ? 'gray' : 'warning'}`}></div>
              </button>
            )
          })}
        </div>
        <div className="sidebar-bottom">
          <div className="sys-status" style={{display: 'flex', gap: 12, padding: 16}}>
              <div className="sys-status-icon" style={{display: 'flex', alignItems: 'center', justifyContent: 'center', color: 'var(--success)'}}>
                <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M22 11.08V12a10 10 0 1 1-5.93-9.14"></path><polyline points="22 4 12 14.01 9 11.01"></polyline></svg>
              </div>
              <div>
                <div className="sys-status-text">System Status</div>
                <div className="sys-status-sub">Healthy</div>
              </div>
            </div>
        </div>
      </aside>
      
      <div className="main-wrapper">
        <header className="topbar">
          <div className="topbar-left">
            <svg height="24" aria-hidden="true" viewBox="0 0 16 16" width="24" fill="var(--text-secondary)"><path d="M8 0c4.42 0 8 3.58 8 8a8.013 8.013 0 0 1-5.45 7.59c-.4.08-.55-.17-.55-.38 0-.27.01-1.13.01-2.2 0-.75-.25-1.23-.54-1.48 1.78-.2 3.65-.88 3.65-3.95 0-.88-.31-1.59-.82-2.15.08-.2.36-1.02-.08-2.12 0 0-.67-.22-2.2.82-.64-.18-1.32-.27-2-.27-.68 0-1.36.09-2 .27-1.53-1.03-2.2-.82-2.2-.82-.44 1.1-.16 1.92-.08 2.12-.51.56-.82 1.28-.82 2.15 0 3.06 1.86 3.75 3.64 3.95-.23.2-.44.55-.51 1.07-.46.21-1.61.55-2.33-.66-.15-.24-.6-.83-1.23-.82-.67.01-.27.38.01.53.34.19.73.9.82 1.13.16.45.68 1.31 2.69.94 0 .67.01 1.3.01 1.49 0 .21-.15.46-.55.38A7.995 7.995 0 0 1 0 8c0-4.42 3.58-8 8-8Z"></path></svg>
            <div className="breadcrumb">
              <span className="bc-org">{me?.username || 'Acme Corp'}</span><span className="bc-sep">/</span>
              <span className="bc-repo">{activeProject?.repo_name || 'Select project'} </span>
            </div>
          </div>
          <div className="topbar-right">
            <div style={{display: 'flex', alignItems: 'center', gap: 8, margin: '0 8px'}}>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path></svg>
              <div className={`toggle-switch ${isDarkTheme ? 'active' : ''}`} onClick={() => setIsDarkTheme(!isDarkTheme)} style={{cursor: 'pointer'}}></div>
            </div>
          </div>
        </header>
        
        <div className="main-content">
          {!activeProject ? (
              <div style={{padding: 40, color: 'var(--text-muted)', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', width: '100%', height: '100%'}}>
                <div style={{width: 72, height: 72, borderRadius: '50%', backgroundColor: 'var(--bg-card)', border: '1px solid var(--border)', display: 'flex', alignItems: 'center', justifyContent: 'center', marginBottom: 24}}>
                  <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{color: 'var(--accent-blue)'}}><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"></path><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z"></path><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"></path><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"></path></svg>
                </div>
                <h3 style={{color: 'var(--text-primary)', marginBottom: 8}}>No project selected</h3>
                <p>Select a project from the sidebar or create a new one.</p>
              </div>
            ) : activeSection === 'dashboard' ? (
              <>
                <div className="center-col dashboard-center">
                  
                <div className="project-dashboard-header card" style={{marginBottom: 16, overflow: 'visible', background: 'var(--panel-header-bg)'}}>
                  <div className="pdh-main" style={{padding: '24px 24px 20px', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', borderBottom: '1px solid rgba(255,255,255,0.06)'}}>
                    <div style={{display: 'flex', alignItems: 'center', gap: 20}}>
                      <div className="ribbon-stack-icon" style={{width: 54, height: 54, fontSize: 18, borderRadius: 14}}>
                        {activeProject.language === 'Go' ? 'Go' : (activeProject.language === 'TypeScript' || activeProject.language === 'Node.js') ? 'JS' : activeProject.language === 'Python' ? 'Py' : 'App'}
                      </div>
                      <div>
                        <div style={{fontSize: 24, fontWeight: 700, color: 'var(--text-primary)', display: 'flex', alignItems: 'center', gap: 12, lineHeight: 1.1, letterSpacing: '-0.02em'}}>
                          {activeProject.repo_name}
                          <span className={`status-dot ${runtime?.running ? 'success' : 'gray'}`}></span>
                        </div>
                        <div style={{fontSize: 13, color: 'var(--text-secondary)', marginTop: 8, display: 'flex', alignItems: 'center', gap: 12}}>
                          <span style={{fontWeight: 500}}>{activeProject.language || 'Unknown Stack'} • {activeProject.project_type || 'Web Service'}</span>
                          {runtime?.target_url && runtime?.running && (
                            <>
                              <span style={{opacity: 0.3}}>|</span>
                              <a href={runtime.target_url} target="_blank" rel="noreferrer" style={{color: 'var(--accent-blue)', display: 'flex', alignItems: 'center', gap: 4, letterSpacing: '0.02em'}}>
                                {runtime.target_url} <svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><line x1="7" y1="17" x2="17" y2="7"></line><polyline points="7 7 17 7 17 17"></polyline></svg>
                              </a>
                            </>
                          )}
                        </div>
                      </div>
                    </div>
                    
                    <div className="pdh-actions" style={{display: 'flex', gap: 12}}>
                      <button className="btn" onClick={() => void analyzeProject(activeProject.id)} disabled={analyzingProjectId === activeProject.id} style={{backgroundColor: 'var(--accent-blue)', color: '#fff', border: 'none', display: 'flex', alignItems: 'center', gap: 8, padding: '8px 16px', fontWeight: 500, borderRadius: 8}}>
                         <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="23 6 13.5 15.5 8.5 10.5 1 18"></polyline><polyline points="17 6 23 6 23 12"></polyline></svg>
                         {analyzingProjectId === activeProject.id ? 'Analyzing...' : 'Analyze'}
                      </button>
                      <button className="btn" onClick={() => void deployProject(activeProject.id)} disabled={deployingProjectId === activeProject.id || !activeProject.has_dockerfile} style={{backgroundColor: 'var(--accent-blue)', color: '#fff', border: 'none', display: 'flex', alignItems: 'center', gap: 8, padding: '8px 16px', fontWeight: 500, borderRadius: 8}}>
                         <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09z"></path><path d="m12 15-3-3a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.35 22.35 0 0 1-4 2z"></path><path d="M9 12H4s.55-3.03 2-4c1.62-1.08 5 0 5 0"></path><path d="M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5"></path></svg>
                         {deployingProjectId === activeProject.id ? 'Deploying...' : 'Deploy'}
                      </button>
                      <button
                        className="btn"
                        onClick={() => { const id = deps[0]?.id; if (id) void rollbackDeployment(id) }}
                        disabled={!deps[0]?.id || deps.length < 2 || rollingBackId === deps[0]?.id}
                        title={deps.length < 2 ? 'Need at least 2 deployments to rollback' : 'Rollback to previous deployment'}
                        style={{backgroundColor: 'var(--surface-muted)', color: 'var(--text-primary)', border: '1px solid var(--surface-muted-border)', display: 'flex', alignItems: 'center', gap: 8, padding: '8px 16px', fontWeight: 500, borderRadius: 8, opacity: (!deps[0]?.id || deps.length < 2) ? 0.5 : 1, cursor: (!deps[0]?.id || deps.length < 2) ? 'not-allowed' : 'pointer'}}
                      >
                         <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><polyline points="1 4 1 10 7 10"></polyline><path d="M3.51 15a9 9 0 1 0 2.13-9.36L1 10"></path></svg>
                         {rollingBackId === deps[0]?.id ? 'Rolling back...' : 'Rollback'}
                      </button>
                    </div>
                  </div>

                  <div className="pdh-stats" style={{display: 'flex', background: 'var(--surface-inset)', padding: '14px 24px', gap: 48, fontSize: 13}}>
                    <div className="pdh-stat" style={{display: 'flex', alignItems: 'center', gap: 10}}>
                      <span style={{color: 'var(--text-muted)', fontSize: 11, textTransform: 'uppercase', fontWeight: 600, letterSpacing: '0.05em'}}>PORT</span>
                      <span style={{color: 'var(--text-primary)', fontWeight: 600}}>{activeProject.detected_port || 'Auto'}</span>
                    </div>
                    <div className="pdh-stat" style={{display: 'flex', alignItems: 'center', gap: 10}}>
                      <span style={{color: 'var(--text-muted)', fontSize: 11, textTransform: 'uppercase', fontWeight: 600, letterSpacing: '0.05em'}}>DOCKERFILE</span>
                      <span className={`r-tag ${activeProject.has_dockerfile ? 'success' : 'danger'}`} style={{padding: '2px 8px'}}>
                        {activeProject.has_dockerfile ? '✓ Available' : '✗ Missing'}
                      </span>
                    </div>
                    <div className="pdh-stat" style={{display: 'flex', alignItems: 'center', gap: 10}}>
                      <span style={{color: 'var(--text-muted)', fontSize: 11, textTransform: 'uppercase', fontWeight: 600, letterSpacing: '0.05em'}}>DEPLOY COMMIT</span>
                      <span style={{color: 'var(--text-primary)', fontFamily: 'monospace', fontWeight: 500, background:'var(--surface-chip)', padding:'2px 6px', borderRadius:4}}>{deps[0]?.commit_sha?.slice(0,7) || 'N/A'}</span>
                    </div>
                    <div className="pdh-stat" style={{display: 'flex', alignItems: 'center', gap: 10, marginLeft: 'auto'}}>
                      <span style={{color: 'var(--text-muted)', fontSize: 11, textTransform: 'uppercase', fontWeight: 600, letterSpacing: '0.05em'}}>STATUS</span>
                      <span style={{color: runtime?.running ? 'var(--success)' : 'var(--text-secondary)', fontWeight: 600}}>{runtime?.running ? 'Online' : 'Offline'}</span>
                    </div>
                  </div>
                </div>

                <div className="analysis-notice" style={{marginBottom: 20, flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center'}}>
                  <div className="analysis-notice-main">
                    <span className={`status-dot ${lastAnalysisResult?.warning_code ? 'warning' : activeProject.has_dockerfile ? 'success' : 'gray'}`}></span>
                    <strong style={{fontWeight: 500}}>
                      {lastAnalysisResult?.dockerfile_committed
                        ? 'Dockerfile committed to repository branch'
                        : (lastAnalysisResult?.pr_url || activeProject.dockerfile_pr_url)
                          ? 'Dockerfile prepared via Pull Request'
                          : activeProject.has_dockerfile
                            ? 'Dockerfile is available in repository'
                            : 'Dockerfile not found. Click Analyze to generate.'}
                    </strong>
                    {(lastAnalysisResult?.pr_url || activeProject.dockerfile_pr_url) && (
                      <a
                        className="analysis-notice-link"
                        href={lastAnalysisResult?.pr_url || activeProject.dockerfile_pr_url}
                        target="_blank"
                        rel="noreferrer"
                        style={{marginLeft: 12}}
                      >
                        Open PR ↗
                      </a>
                    )}
                  </div>
                  
                  <div style={{display: 'flex', gap: 16, alignItems: 'center'}}>
                    {lastAnalysisResult?.warning_details && (
                      <span className="analysis-notice-warning">{lastAnalysisResult.warning_details}</span>
                    )}
                    {(!lastAnalysisResult?.warning_details && activeProject.analysis_completed_at) ? (
                      <span className="analysis-notice-meta">Analyzed: {new Date(activeProject.analysis_completed_at).toLocaleString()}</span>
                    ) : null}
                  </div>
                </div>
                <div className="metrics-title">Metrics</div>
                {metrics?.note && (
                  <div style={{marginBottom: 12, color: 'var(--text-muted)', fontSize: 13}}>{metrics.note}</div>
                )}
                <div className="metrics-row">
                  <div className="metric-card metric-cpu">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d="M4 12h5l2-4 2 8 2-4h5"/></svg>
                      </span>
                      CPU
                    </div>
                    <div className="m-val-row"><span className="m-val">{typeof metrics?.cpu_usage === 'number' ? (isRemoteProject ? metrics.cpu_usage.toFixed(2) : metrics.cpu_usage.toFixed(0)) : '0'}</span><span className="m-unit">%</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.cpu_usage || '0') ? "M0 38 L 150 38" : "M0 30 Q 15 25, 30 28 T 60 20 T 90 22 T 120 15 T 150 18"} /></svg>
                  </div>

                  <div className="metric-card metric-memory">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d="M8 5h8v14H8z"/><path d="M10 8h4M10 11h4M10 14h4"/></svg>
                      </span>
                      Memory
                    </div>
                    <div className="m-val-row"><span className="m-val">{typeof metrics?.memory_usage === 'number' ? (isRemoteProject ? metrics.memory_usage.toFixed(2) : ((metrics.memory_usage < 100) ? metrics.memory_usage.toFixed(0) : '0')) : '0'}</span><span className="m-unit">%</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.memory_usage || '0') ? "M0 38 L 150 38" : "M0 35 Q 20 30, 40 35 T 70 28 T 110 30 T 150 25"} /></svg>
                  </div>

                  <div className="metric-card metric-rate">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d="M3 12h18"/><path d="m15 6 6 6-6 6"/></svg>
                      </span>
                      Request Rate
                    </div>
                    <div className="m-val-row"><span className="m-val">{isRemoteProject ? 'N/A' : (metrics?.request_rate?.toFixed(0) || '0')}</span><span className="m-unit">{isRemoteProject ? '' : 'rps'}</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.request_rate || '0') ? "M0 38 L 150 38" : "M0 35 Q 25 30, 50 20 T 90 15 T 150 10"} /></svg>
                  </div>

                  <div className="metric-card metric-error">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 8v5"/><path d="M12 16h.01"/></svg>
                      </span>
                      Error Rate
                    </div>
                    <div className="m-val-row"><span className="m-val">{typeof metrics?.error_rate === 'number' ? metrics.error_rate.toFixed(2) : '0.00'}</span><span className="m-unit">%</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.error_rate || '0') ? "M0 38 L 150 38" : "M0 30 Q 25 32, 50 25 T 90 35 T 150 15"} /></svg>
                  </div>

                  <div className="metric-card metric-latency">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 6v6l3 2"/></svg>
                      </span>
                      Latency P95
                    </div>
                    <div className="m-val-row"><span className="m-val">{typeof metrics?.latency_p95_ms === 'number' ? metrics.latency_p95_ms.toFixed(0) : '0'}</span><span className="m-unit">ms</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.latency_p95_ms || '0') ? "M0 38 L 150 38" : "M0 30 Q 20 20, 45 25 T 80 15 T 150 18"} /></svg>
                  </div>

                  <div className="metric-card metric-restarts">
                    <div className="m-title">
                      <span className="metric-icon">
                        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d="M4 7h7v7"/><path d="M20 17h-7v-7"/><path d="M20 7a8 8 0 0 0-14-2"/><path d="M4 17a8 8 0 0 0 14 2"/></svg>
                      </span>
                      Pod Restarts
                    </div>
                    <div className="m-val-row"><span className="m-val">{metrics?.pod_restarts || '0'}</span></div>
                    <svg className="m-chart" viewBox="0 0 150 40" preserveAspectRatio="none"><path fill="none" strokeWidth="2" d={!parseFloat(metrics?.pod_restarts || '0') ? "M0 38 L 150 38" : "M0 20 Q 25 15, 50 25 T 100 28 T 150 30"} /></svg>
                  </div>
                </div>
                <div className="bottom-split">
                  <div className="card">
                    <div className="table-head"><div className="table-title">Deployment History</div></div>
                    <div className="data-table-wrapper" style={{flex: 1, overflowY: 'auto'}}>
                      <table className="data-table">
                        <thead><tr><th>Version</th><th>Commit</th><th>Status</th><th>Date</th><th>URL</th></tr></thead>
                        <tbody>
                          {deps.slice(0, 4).map((d:any) => (
                            <tr key={d.id}>
                              <td><span className="c-ver" title={d.version || d.image_tag || 'Latest'}>
                                {d.version ? d.version.split('-')[0] : (d.image_tag ? d.image_tag.split(':')[1] || d.image_tag : 'latest')}
                              </span></td>
                              <td><span className="c-sha">{d.commit_sha?.slice(0,7) || 'N/A'} 🗐</span></td>
                              <td><span className={`badge ${d.status === 'success' ? 'success' : d.status === 'failed' ? 'danger' : 'warning'}`}>✓ {d.status}</span></td>
                              <td>{new Date(d.created_at).toLocaleDateString()}</td>
                              <td><a href={d.url || '#'} target="_blank" rel="noreferrer" className="c-link">{d.url ? 'link' : '-'}</a></td>
                            </tr>
                          ))}
                          {deps.length === 0 && (
                            <tr><td colSpan={5} style={{textAlign:'center', padding: '20px'}}>No deployments yet</td></tr>
                          )}
                        </tbody>
                      </table>
                    </div>
                    <button className="btn" style={{width: '100%', marginTop: 'auto', backgroundColor: 'var(--surface-muted-3)', border: 'none', borderTop: '1px solid var(--border)', borderRadius: '0 0 8px 8px', padding: 12, color: 'var(--text-muted)'}} onClick={() => setActiveSection('deployments')}>View all deployments</button>
                  </div>
                  <div className="card">
                    <div className="logs-head">
                      <div className="logs-head-left">Logs <span style={{marginLeft: 8, fontSize: 13, color: 'var(--text-muted)'}}>{activeProject.repo_name}</span></div>
                    </div>
                    <div className="logs-body">
                         {logsText ? (
                           logsText.split('\n').slice(-22).map((l: string, i: number) => {
                             const cleanLine = stripAnsi(l)
                             if (!cleanLine.trim()) return null;
                             
                             let level = 'INFO'
                             if (cleanLine.includes('WARN') || cleanLine.includes('WRN') || cleanLine.includes('warn')) level = 'WARN'
                             if (cleanLine.includes('ERR') || cleanLine.includes('FAIL') || cleanLine.includes('error')) level = 'ERROR'
                             
                             // Parse classic formatting like "2023-11-20T10:10:10Z [INFO] message"
                             let timeMatch = cleanLine.match(/^\[?(20\d\d-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z?)\]?/) || cleanLine.match(/^(\d{4}\/\d{2}\/\d{2} \d{2}:\d{2}:\d{2})/);
                             let timeStr = timeMatch ? timeMatch[1] : '';
                             let msgStart = timeMatch ? timeMatch[0].length : 0;
                             
                             // Also strip the log level text out of the display message if we parsed it out
                             let rawMsg = cleanLine.substring(msgStart).trim();
                             rawMsg = rawMsg.replace(/^(?:\[)?(?:INFO|WARN|ERROR|ERR|WRN)(?:\])?\s*:?\s*/i, '');
                             
                             if (!timeStr) {
                               timeStr = new Date().toLocaleTimeString();
                             } else {
                               // Make time look cleaner
                               timeStr = new Date(timeStr).toLocaleTimeString();
                             }

                             return (
                               <div className="log-line" key={i}>
                                 <span className="log-time" style={{color: 'var(--text-muted)', width: 90, flexShrink: 0, paddingRight: 10}}>{timeStr}</span>
                                 <span className={`log-level ${level}`} style={{color: level === 'INFO' ? 'var(--accent-blue)' : 'var(--text-secondary)', width: 50, flexShrink: 0, fontWeight: 600}}>{level}</span>
                                 <span className="log-msg" style={{color: 'var(--text-secondary)', whiteSpace:'pre-wrap', wordBreak:'break-word'}}>{rawMsg || cleanLine}</span>
                               </div>
                             )
                           })
                         ) : (
                           <div style={{color:'var(--text-muted)', padding:'20px'}}>{logsNote || 'No logs available'}</div>
                         )}
                    </div>
                  </div>
                </div>
              </div>
              <div className="right-col">
                <div className="card">
                  <div className="side-card-head">Project Settings <span>⚙️</span></div>
                  <div className="side-card-body">
                    <div className="rs-row"><span className="rs-label">Environment</span><span className="rs-val-badge purple">{activeProject.environment || 'Production'}</span></div>
                    <div className="rs-row">
                      <span className="rs-label">Tags</span>
                      <div className="rs-tags">
                        {(activeProject.tags || []).map((t: string) => <span key={t} className="tag-gray">{t}</span>)}
                        <span className="tag-gray" style={{cursor: 'pointer'}}>+</span>
                      </div>
                    </div>
                    <div className="rs-row"><span className="rs-label">Deploy Target</span><span className="rs-val-badge" style={{color: 'var(--accent-blue)', borderColor: 'rgba(var(--accent-rgb), 0.35)', background: 'rgba(var(--accent-rgb), 0.14)'}}>
                       {activeProject.deploy_mode === 'remote_ssh' ? 'Remote SSH' : 'Local K8s'}
                    </span></div>
                    <div className="target-block">
                      <div className="tb-title">Deploy Target Details</div>
                      <div style={{display:'flex', alignItems:'center', gap: 10, marginBottom: 12, fontSize: 13, fontWeight: 600}}>
                        <span style={{background: 'var(--accent-blue)', color:'white', width: 24, height: 24, borderRadius: '50%', display:'flex', alignItems:'center', justifyContent:'center'}}>
                          {activeProject.deploy_mode === 'remote_ssh' ? 'S' : 'K'}
                        </span>
                        {activeProject.deploy_mode === 'remote_ssh' ? 'Remote SSH' : 'Local K8s'}
                      </div>
                      {activeProject.deploy_mode === 'remote_ssh' ? (
                        <>
                          <div className="tb-item"><span className="tb-label">Host</span><span className="tb-val">{activeProject.remote_host || 'Not set'}</span></div>
                          <div className="tb-item"><span className="tb-label">User</span><span className="tb-val">{activeProject.remote_user || 'Not set'}</span></div>
                          <div className="tb-item"><span className="tb-label">Port</span><span className="tb-val">{activeProject.remote_port || 22}</span></div>
                          <div className="tb-item"><span className="tb-label">Auth</span><span className="tb-val">{activeProject.remote_auth_type || 'password'}</span></div>
                        </>
                      ) : (
                        <>
                          <div className="tb-item"><span className="tb-label">Namespace</span><span className="tb-val">default</span></div>
                          <div className="tb-item"><span className="tb-label">Context</span><span className="tb-val">minikube</span></div>
                        </>
                      )}
                    </div>
                    <button className="btn" style={{width: '100%', marginTop: 16, backgroundColor: 'var(--surface-muted-2)', border: 'none'}} onClick={() => setActiveSection('settings')}>Manage Settings</button>
                  </div>
                </div>
                <div className="card" style={{flex: 1, display: 'flex', flexDirection: 'column', minHeight: 0}}>
                  <div className="side-card-head" style={{borderBottom: 'none'}}>Files</div>
                  <div className="side-card-body" style={{flex: 1, display: 'flex', flexDirection: 'column', paddingTop: 0, minHeight: 0}}>
                    <div style={{display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16}}>
                      <div style={{background: 'var(--surface-chip)', padding: '6px 12px', borderRadius: 8, display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, border: '1px solid var(--surface-chip-border)', maxWidth: '70%', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap'}}>
                        <span style={{color: 'var(--text-muted)'}}>Path:</span>
                        <span>{fileBrowserPath || '/'}</span>
                      </div>
                      <div style={{display: 'flex', gap: 8}}>
                        <button className="icon-btn" style={{width: 28, height: 28, fontSize: 12}} title="Root" onClick={() => fetchFiles(activeProject.id, '')}>/</button>
                        <button className="icon-btn" style={{width: 28, height: 28, fontSize: 12}} title="Up" onClick={() => {
                          const parts = fileBrowserPath.split('/').filter(Boolean)
                          parts.pop()
                          fetchFiles(activeProject.id, parts.join('/'))
                        }}>..</button>
                        <button className="icon-btn" style={{width: 28, height: 28, fontSize: 14}} title="Refresh" onClick={() => fetchFiles(activeProject.id, fileBrowserPath)}>R</button>
                      </div>
                    </div>
                    <div className="file-tree-wrap">
                    <div className="file-tree" style={{flex: 1, overflowY: 'auto'}}>
                      {filesLoading ? (
                        <div style={{color:'var(--text-muted)', paddingTop: '10px'}}>Loading files...</div>
                      ) : filesError ? (
                        <div style={{color:'var(--text-secondary)', paddingTop: '10px'}}>{filesError}</div>
                      ) : filesForActive.length > 0 ? (
                         filesForActive.map((f: any) => (
                           <div className="file-item" key={f.path} onClick={async () => {
                             if (f.type === 'dir') {
                               fetchFiles(activeProject.id, f.path)
                               return
                             }
                             if (f.type === 'file') {
                               await openFile(activeProject.id, f.path)
                             }
                           }} style={{cursor: 'pointer', padding: '8px 4px', display: 'flex', justifyContent: 'space-between', alignItems: 'center', borderRadius: 6}}>
                             <div className="f-left" style={{display: 'flex', alignItems: 'center', gap: 8}}>
                               {f.type === 'dir' && <span style={{fontSize: 10, color: 'var(--text-muted)', width: 12}}>{'>'}</span>}
                               {f.type !== 'dir' && <span style={{width: 12}}></span>}
                               <svg width="16" height="16" viewBox="0 0 16 16" fill={f.type === 'dir' ? 'var(--accent-blue)' : 'var(--text-muted)'} style={{marginRight: 4}}>
                                 {f.type === 'dir' ? (
                                    <path d="M1.75 3C1.33579 3 1 3.33579 1 3.75V12.25C1 12.6642 1.33579 13 1.75 13H14.25C14.6642 13 15 12.6642 15 12.25V5.25C15 4.83579 14.6642 4.5 14.25 4.5H7.71216L6.5 3H1.75Z"/>
                                 ) : (
                                    <path fillRule="evenodd" clipRule="evenodd" d="M3.75 2C3.33579 2 3 2.33579 3 2.75V13.25C3 13.6642 3.33579 14 3.75 14H12.25C12.6642 14 13 13.6642 13 13.25V5.5L8.5 2H3.75ZM8 5V3H4V13H12V6H9C8.44772 6 8 5.55228 8 5Z"/>
                                 )}
                               </svg>
                               <span style={{fontSize: 13, color: f.type === 'dir' ? 'var(--text-primary)' : 'var(--text-secondary)'}}>{f.name}</span>
                             </div>
                             <span style={{color: 'var(--text-muted)', letterSpacing: 1, fontSize: 11}}>{f.type === 'dir' ? 'DIR' : `${f.size || 0} b`}</span>
                           </div>
                         ))
                      ) : (
                        <div style={{color:'var(--text-muted)', paddingTop: '10px'}}>No files in this folder</div>
                      )}
                    </div>
                    </div>
                    <a className="file-repo-footer" href={activeProject.repo_url} target="_blank" rel="noreferrer" style={{display:'block', marginTop: 'auto', paddingTop: 16}}>
                      <button className="btn" style={{width: '100%', backgroundColor: 'var(--surface-muted-3)', border: '1px solid var(--surface-chip-border)', display: 'flex', justifyContent: 'center', alignItems: 'center', gap: 8, padding: 12}}>
                        <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor">
                          <path fillRule="evenodd" clipRule="evenodd" d="M8 0C3.58 0 0 3.58 0 8C0 11.54 2.29 14.53 5.47 15.59C5.87 15.66 6.02 15.42 6.02 15.21C6.02 15.02 6.01 14.39 6.01 13.72C3.78 14.2 3.31 12.64 3.31 12.64C2.95 11.71 2.45 11.47 2.45 11.47C1.74 11 2.5 11.02 2.5 11.02C3.28 11.07 3.69 11.8 3.69 11.8C4.4 13 5.49 12.65 5.92 12.45C5.99 11.96 6.19 11.62 6.4 11.42C4.62 11.22 2.75 10.53 2.75 7.58C2.75 6.74 3.05 6.05 3.53 5.51C3.45 5.31 3.19 4.54 3.61 3.5C3.61 3.5 4.25 3.29 6.01 4.49C6.62 4.32 7.31 4.24 8 4.24C8.69 4.24 9.38 4.32 9.99 4.49C11.75 3.29 12.39 3.5 12.39 3.5C12.81 4.54 12.55 5.31 12.47 5.51C12.95 6.05 13.25 6.74 13.25 7.58C13.25 10.54 11.37 11.21 9.59 11.41C9.85 11.64 10.08 12.08 10.08 12.75C10.08 13.72 10.07 14.5 10.07 15.21C10.07 15.42 10.22 15.67 10.63 15.59C13.82 14.53 16 11.53 16 8C16 3.58 12.42 0 8 0Z"/>
                        </svg>
                        Open in Repo
                      </button>
                    </a>
                  </div>
                </div>
              </div>
            </>
            ) : activeSection === 'files' ? (
              <div className="center-col" style={{flexDirection: 'column', flex: 1}}>
                <div style={{display:'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16}}>
                  <h2 style={{fontSize: 20}}>File Viewer</h2>
                  <button className="btn" onClick={() => { setActiveSection('dashboard'); setSelectedFilePath(null); setFileContent(''); }}>Close</button>
                </div>
                
                <div className="card" style={{flex: 1, display: 'flex', flexDirection: 'column', minHeight: 0}}>
                   <div className="side-card-head" style={{borderBottom: '1px solid var(--border)'}}>
                     <span style={{color:'white', fontWeight: 600}}>
                       {selectedFilePath || 'Select a file from the sidebar'}
                     </span>
                   </div>
                   <div className="side-card-body" style={{flex: 1, overflowY: 'auto', padding: 0, backgroundColor: 'var(--bg-input)'}}>
                     {selectedFilePath ? (
                       <pre style={{margin: 0, padding: 16, color: 'var(--text-secondary)', fontSize: 13, fontFamily: 'monospace', whiteSpace: 'pre-wrap', wordBreak: 'break-all'}}>
                         {fileContent}
                       </pre>
                     ) : (
                       <div style={{display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%', color: 'var(--text-muted)'}}>
                         No file selected
                       </div>
                     )}
                   </div>
                </div>
              </div>
            ) : activeSection === 'deployments' ? (
              <div className="center-modal-wrap">
                <div className="center-modal-panel card">
                  <div className="center-modal-head">
                    <h2>Deployment History · {activeProject.repo_name}</h2>
                    <button className="btn" onClick={() => setActiveSection('dashboard')}>Close</button>
                  </div>
                  <div className="data-table-wrapper" style={{maxHeight: '68vh', overflowY: 'auto'}}>
                    <table className="data-table">
                      <thead><tr><th>Version</th><th>Commit</th><th>Status</th><th>Date</th><th>URL</th></tr></thead>
                      <tbody>
                        {deps.map((d:any) => (
                          <tr key={d.id}>
                            <td><span className="c-ver" title={d.version || d.image_tag || 'Latest'}>{d.version ? d.version.split('-')[0] : (d.image_tag ? d.image_tag.split(':')[1] || d.image_tag : 'latest')}</span></td>
                            <td><span className="c-sha">{d.commit_sha?.slice(0,7) || 'N/A'} 🗐</span></td>
                            <td><span className={`badge ${d.status === 'success' ? 'success' : d.status === 'failed' ? 'danger' : 'warning'}`}>✓ {d.status}</span></td>
                            <td>{new Date(d.created_at).toLocaleString()}</td>
                            <td><a href={d.url || '#'} target="_blank" rel="noreferrer" className="c-link">{d.url ? 'open' : '-'}</a></td>
                          </tr>
                        ))}
                        {deps.length === 0 && <tr><td colSpan={5} style={{textAlign:'center', padding: '24px'}}>No deployments yet</td></tr>}
                      </tbody>
                    </table>
                  </div>
                </div>
              </div>
            ) : activeSection === 'settings' ? (
              <div className="center-modal-wrap">
                <div className="center-modal-panel card">
                  <div className="center-modal-head">
                    <h2>Project Settings · {activeProject.repo_name}</h2>
                    <button className="btn" onClick={() => setActiveSection('dashboard')}>Close</button>
                  </div>
                  <div className="card-body settings-grid-wrap">
                    <div>
                      <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Container Port (Internal)</label>
                      <input type="text" className="input" style={{width: '100%'}} defaultValue={activeProject.detected_port || ''} placeholder="e.g. 8080" />
                    </div>
                    <div>
                      <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Environment Variables</label>
                      <textarea className="input" style={{width: '100%', fontFamily: 'monospace', minHeight: 100}} placeholder="KEY=value&#10;DB_PASS=secret" defaultValue="NODE_ENV=production"></textarea>
                    </div>
                    <div style={{display: 'flex', gap: 16}}>
                      <div style={{flex: 1}}>
                        <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Deploy Target</label>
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
                      <div style={{background: 'var(--surface-muted-3)', padding: 16, borderRadius: 10, border: '1px solid var(--surface-muted-border)', display: 'flex', flexDirection: 'column', gap: 16}}>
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
                    <div>
                      <label style={{display: 'block', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8}}>Docker Build Args</label>
                      <input type="text" className="input" style={{width: '100%'}} placeholder="e.g. NPM_TOKEN=xyz" />
                    </div>
                    
                    <div style={{borderTop: '1px solid rgba(255,255,255,0.08)', paddingTop: 20, marginTop: 10, display: 'flex', justifyContent: 'space-between', alignItems: 'center'}}>
                      <button className="btn btn-primary" onClick={saveSettings} disabled={savingSettings} style={{padding: '10px 24px', opacity: savingSettings ? 0.7 : 1}}>{savingSettings ? 'Saving...' : 'Save Changes'}</button>
                      <button className="btn" style={{backgroundColor: 'var(--surface-muted)', color: 'var(--text-secondary)', border: '1px solid var(--border)'}}>Delete Project</button>
                    </div>
                  </div>
                </div>
              </div>
            ) : (
              <div className="center-col" style={{flexDirection: 'column'}}>
                <h2 style={{fontSize: 20, marginBottom: 20}}>{activeSection.charAt(0).toUpperCase() + activeSection.slice(1)} - {activeProject.repo_name}</h2>
                <div className="card"><div className="card-body">Select Dashboard from Menu to see full view.</div></div>
              </div>
            )}
        </div>
      </div>
      
      {isModalOpen && (
        <div className="modal-backdrop" onClick={(e) => { if (e.target === e.currentTarget) setIsModalOpen(false) }}>
          <div className="modal">
            <div className="modal-head">
              <div>
                <div className="modal-title">Add Project</div>
                <div className="modal-subtitle">Select a repository from your GitHub account</div>
              </div>
              <button className="icon-btn" onClick={() => setIsModalOpen(false)}>✕</button>
            </div>
            <div style={{ padding: '20px 20px 0' }}><input className="input" placeholder="Search repositories…" value={repoQuery} onChange={(e) => setRepoQuery(e.target.value)} autoFocus /></div>
            <div className="repo-list">
              {reposLoading && <div style={{ padding: '16px', textAlign: 'center', color: 'var(--text-muted)' }}>Loading...</div>}
              {!reposLoading && repoLoadError && <div style={{ padding: '16px', textAlign: 'center', color: 'var(--danger)' }}>{repoLoadError}</div>}
              {!reposLoading && !repoLoadError && filteredRepos.length === 0 && (
                <div style={{ padding: '16px', textAlign: 'center', color: 'var(--text-muted)' }}>
                  {githubRepos.length === 0 ? 'No repositories found in your GitHub account.' : 'No repositories match your search.'}
                </div>
              )}
              {!reposLoading && filteredRepos.map((r) => (
                <button key={r.full_name} className={`repo-item ${selectedRepo?.full_name === r.full_name ? 'repo-item--selected' : ''}`} onClick={() => setSelectedRepo(r)}>
                  <div className="repo-name">{r.full_name}</div>
                  <div className="repo-meta"><span>{r.private ? '🔒 Private' : '🌐 Public'}</span><span>Branch: {r.default_branch}</span></div>
                </button>
              ))}
            </div>
            <div className="modal-actions">
              <button className="btn" onClick={() => setIsModalOpen(false)}>Cancel</button>
              <button className="btn btn-primary" onClick={() => void addProject()} disabled={!selectedRepo || addingRepo}>
                {addingRepo ? 'Adding…' : 'Add Project'}
              </button>
            </div>
          </div>
        </div>
      )}

      {deps.length > 0 && deps[0].status === 'success' && (
        <div className="toast">
          <div className="toast-icon">✓</div>
          <div>
            <div className="toast-title">Deployment successful</div>
            <div className="toast-sub">{activeProject?.repo_name} {deps[0].version || deps[0].image_tag} has been deployed</div>
          </div>
          <button className="toast-close" onClick={(e) => e.currentTarget.parentElement!.style.display='none'}>✕</button>
        </div>
      )}
    </div>
  )
}

export default DashboardPage;










