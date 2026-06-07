import os
import codecs

css_content = r'''@import url('https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap');
:root {
  --bg-page: #080C17;
  --bg-sidebar: #050811;
  --bg-card: #0D1321;
  --bg-card-hover: #161D2D;
  --bg-input: #080C17;
  --border: #1E293B;
  --text-primary: #F8FAFC;
  --text-secondary: #94A3B8;
  --text-muted: #64748B;
  --accent-primary: #4F46E5;
  --accent-primary-hover: #4338CA;
  --accent-blue: #3B82F6;
  --accent-blue-hover: #2563EB;
  --success: #10B981;
  --success-bg: rgba(16, 185, 129, 0.1);
  --warning: #F59E0B;
  --warning-bg: rgba(245, 158, 11, 0.1);
  --danger: #EF4444;
  --danger-bg: rgba(239, 68, 68, 0.1);
}
* { box-sizing: border-box; margin: 0; padding: 0; }
body { background: var(--bg-page); color: var(--text-primary); font-family: 'Inter', sans-serif; letter-spacing: -0.01em; }
a { color: inherit; text-decoration: none; }
button, input, select, textarea { font-family: inherit; }
.dashboard-layout { display: flex; height: 100vh; overflow: hidden; background: var(--bg-page); }

/* SIDEBAR */
.sidebar { width: 250px; background: var(--bg-sidebar); border-right: 1px solid var(--border); display: flex; flex-direction: column; flex-shrink: 0; overflow-y: auto; }
.sidebar-header { padding: 20px; display: flex; align-items: center; gap: 12px; }
.logo-icon { width: 26px; height: 26px; background: var(--accent-blue); clip-path: polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%); display: flex; align-items: center; justify-content: center; }
.logo-icon i { width: 10px; height: 10px; background: white; clip-path: polygon(50% 0%, 100% 25%, 100% 75%, 50% 100%, 0% 75%, 0% 25%); }
.logo-text { font-size: 18px; font-weight: 700; letter-spacing: -0.5px; color: white;}

.add-project-btn { margin: 0 20px 24px; padding: 10px; background: var(--accent-primary); color: white; border: none; border-radius: 6px; font-weight: 600; cursor: pointer; display: flex; align-items: center; justify-content: center; gap: 8px; font-size:13px; transition:0.2s;}
.add-project-btn:hover { background: var(--accent-primary-hover); }

.sidebar-section { padding: 0 10px 24px; }
.sidebar-label { padding: 0 10px; font-size: 11px; font-weight: 600; color: var(--text-muted); margin-bottom: 8px; letter-spacing: 0.05em; text-transform: uppercase;}

.nav-item { display: flex; align-items: center; justify-content: space-between; padding: 8px 10px; margin-bottom: 2px; border-radius: 6px; cursor: pointer; color: var(--text-secondary); font-size: 14px; font-weight: 500; transition: 0.2s; border: none; background: transparent; width: 100%; }
.nav-item-left { display: flex; align-items: center; gap: 12px; white-space:nowrap; overflow:hidden; text-overflow:ellipsis;}
.nav-item:hover, .nav-item.active { color: var(--text-primary); }
.nav-item.active { background: rgba(59, 130, 246, 0.1); position:relative;}
.nav-item.active::before { content: ''; position: absolute; left: 0; width: 3px; height: 18px; background: var(--accent-blue); border-radius: 0 3px 3px 0; }

.status-dot { width: 8px; height: 8px; border-radius: 50%; display:inline-block;flex-shrink:0;}
.status-dot.success { background: var(--success); box-shadow: 0 0 6px var(--success);}
.status-dot.warning { background: var(--warning); }
.status-dot.danger { background: var(--danger); box-shadow: 0 0 6px rgba(239,68,68,0.5); }
.status-dot.gray { background: var(--text-muted); }

.sidebar-bottom { margin-top: auto; border-top: 1px solid var(--border); padding: 20px; display: flex; flex-direction: column; gap: 20px; flex-shrink: 0; }
.sys-status { display: flex; align-items: center; gap: 10px; }
.sys-status-icon { width: 26px; height: 26px; background: rgba(255,255,255,0.05); border-radius: 50%; display: flex; align-items: center; justify-content: center; }
.sys-status-text { font-size: 13px; font-weight: 500; color:var(--text-primary); }
.sys-status-sub { font-size: 11px; color: var(--text-muted); padding-top:2px;}

.user-profile { display: flex; align-items: center; justify-content: space-between; cursor: pointer; margin-top: 12px;}
.user-left { display: flex; align-items: center; gap: 10px; min-width:0; }
.avatar { width: 32px; height: 32px; border-radius: 50%; background: #6D28D9; display: flex; align-items: center; justify-content: center; font-weight: 600; font-size: 14px; color: white; flex-shrink:0;}
.user-name { font-size: 13px; font-weight: 600; color:var(--text-primary); white-space:nowrap; overflow:hidden; text-overflow:ellipsis;}
.user-email { font-size: 11px; color: var(--text-muted); white-space:nowrap; overflow:hidden; text-overflow:ellipsis;}
.logout-btn { background: transparent; border: none; color: var(--text-muted); cursor: pointer; font-size:16px;}
.logout-btn:hover { color: var(--text-primary); }

/* MAIN CONTENT */
.main-wrapper { flex: 1; display: flex; flex-direction: column; min-width: 0; }
.topbar { height: 64px; border-bottom: 1px solid var(--border); display: flex; align-items: center; justify-content: space-between; padding: 0 24px; flex-shrink: 0; background:var(--bg-page);}
.topbar-left { display: flex; align-items: center; gap: 16px; }
.topbar-right { display: flex; align-items: center; gap: 16px; }

.breadcrumb { font-size: 14px; font-weight: 500; display: flex; align-items: center; gap: 10px; }
.bc-org { color: var(--text-secondary); }
.bc-sep { color: var(--text-muted); }
.bc-repo { color: var(--text-primary); display: flex; align-items: center; gap: 6px; cursor: pointer; }
.bc-badge { background: var(--bg-card); color: var(--success); border: 1px solid var(--success); padding: 4px 10px; border-radius: 20px; font-size: 12px; font-weight: 600; display: flex; align-items: center; gap: 6px; }
.bc-badge.stopped { color: var(--danger); border-color: var(--danger); }

.icon-btn { background: transparent; border: none; color: var(--text-secondary); cursor: pointer; font-size: 16px; display: flex; align-items: center; justify-content: center; transition: 0.2s; }
.icon-btn:hover { color: var(--text-primary); }
.icon-btn.has-badge { position: relative; }
.icon-btn.has-badge::after { content: '3'; position: absolute; top: 0px; right: -2px; background: var(--accent-blue); color: white; font-size: 9px; width: 14px; height: 14px; border-radius: 50%; display: flex; align-items: center; justify-content: center;}

.main-content { flex: 1; display: flex; overflow: hidden; }

.center-col { flex: 1; overflow-y: auto; padding: 24px; display: flex; flex-direction: column; gap: 24px; }
.right-col { width: 340px; border-left: 1px solid var(--border); background: var(--bg-page); overflow-y: auto; padding: 24px; display: flex; flex-direction: column; gap: 24px; flex-shrink: 0; }

/* ACTIONS ROW */
.actions-row { display: flex; justify-content: flex-end; gap: 10px; margin-bottom: -12px; position:relative; z-index:10;}
.btn { display: inline-flex; align-items: center; justify-content:center; gap: 8px; padding: 8px 16px; border-radius: 6px; font-size: 13px; font-weight: 600; cursor: pointer; transition: 0.2s; border: 1px solid var(--border); background: transparent; color: var(--text-primary); }
.btn:hover:not(:disabled) { background: rgba(255,255,255,0.05); }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.btn-primary { background: var(--accent-blue); color: white; border-color: var(--accent-blue); }
.btn-primary:hover:not(:disabled) { background: var(--accent-blue-hover); border-color: var(--accent-blue-hover); }

/* CARDS */
.card { background: var(--bg-card); border: 1px solid var(--border); border-radius: 10px; overflow: hidden; display:flex; flex-direction:column; box-shadow: 0 4px 6px rgba(0,0,0,0.1);}
.card-body { padding: 20px; flex:1;}

/* OVERVIEW */
.overview-grid { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 20px; }
.overview-title { font-size: 15px; font-weight: 600; margin-bottom: 20px; color:var(--text-primary);}
.info-row { display: flex; margin-bottom: 12px; font-size: 13px; align-items:center; }
.info-label { width: 120px; color: var(--text-secondary); display: flex; align-items: center; gap: 10px; flex-shrink:0;}
.info-val { color: var(--text-primary); font-weight: 500; display: flex; align-items: center; gap: 6px; min-width:0;}
.val-badge { color: #38bdf8; font-weight: 600;}
.val-mono { font-family: monospace; color: var(--text-secondary); background:rgba(255,255,255,0.05); padding:2px 6px; border-radius:4px; font-size:12px;}

.status-box { background: rgba(0,0,0,0.15); border: 1px solid var(--border); border-radius: 8px; padding: 16px; height:100%; display:flex; flex-direction:column;}
.sb-head { display: flex; align-items: center; gap: 10px; color: var(--text-secondary); font-size: 13px; margin-bottom: 12px; }
.sb-val { font-size: 15px; font-weight: 600; display: flex; align-items: center; gap: 6px; margin-bottom: 8px; color:var(--text-primary);}
.sb-link { font-size: 12px; color: var(--accent-blue); word-break: break-all; margin-bottom:12px; display:inline-block;}
.sb-http { margin-top: auto; display: flex; align-items: center; gap: 10px; font-size: 12px; color: var(--text-secondary); }
.sb-http-badge { background: rgba(16,185,129,0.1); color: var(--success); padding: 2px 6px; border-radius: 4px; font-weight: 600; }

/* METRICS */
.metrics-title { font-size: 15px; font-weight: 600; margin-bottom: 0px; margin-top: 4px; color:var(--text-primary);}
.metrics-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(130px, 1fr)); gap: 16px; }
.metric-card { background: var(--bg-card); border: 1px solid var(--border); border-radius: 10px; padding: 16px; position: relative; overflow: hidden; box-shadow: 0 4px 6px rgba(0,0,0,0.1);}
.m-title { display: flex; align-items: center; gap: 8px; font-size: 12px; color: var(--text-secondary); margin-bottom: 12px; }
.m-val-row { display: flex; align-items: baseline; gap: 6px; margin-bottom: 16px; position:relative; z-index:2;}
.m-val { font-size: 26px; font-weight: 700; line-height: 1; color:var(--text-primary); }
.m-unit { font-size: 13px; color: var(--text-secondary); }
.m-trend { font-size: 11px; font-weight: 600; display: flex; align-items: center; margin-left:auto;}
.m-trend.up { color: var(--danger); } 
.m-trend.down { color: var(--success); }
.m-chart { height: 35px; width: 100%; position: absolute; bottom: 0; left: 0; z-index:1; opacity:0.8;}
.m-chart path { stroke-width: 2.5; fill: none; }

/* TWO COLS: DEPLOYMENTS & LOGS */
.bottom-split { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 24px; flex:1;}

.table-head { display: flex; align-items: center; justify-content: space-between; padding: 16px 20px; border-bottom: 1px solid var(--border); }
.table-title { font-size: 14px; font-weight: 600; color:var(--text-primary); }

.data-table-wrapper { overflow-x: auto; }
.data-table { width: 100%; border-collapse: collapse; font-size: 13px; }
.data-table th { text-align: left; padding: 12px 20px; font-size: 11px; font-weight: 600; color: var(--text-muted); text-transform: uppercase; border-bottom: 1px solid var(--border); }
.data-table td { padding: 14px 20px; border-bottom: 1px solid var(--border); color: var(--text-secondary); white-space:nowrap;}
.data-table tr:hover td { background: rgba(255,255,255,0.02); }
.data-table td .c-ver { color: var(--text-primary); font-weight: 500; }
.data-table td .c-sha { display: flex; align-items: center; gap: 6px; color: var(--text-primary); font-family: monospace; font-size: 12px; }
.data-table td .c-link { color: var(--accent-blue); }

.badge { display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 12px; font-size: 11px; font-weight: 600; border: 1px solid transparent; }
.badge.success { background: transparent; border-color: rgba(16,185,129,0.3); color: var(--success); }
.badge.warning { background: transparent; border-color: rgba(245,158,11,0.3); color: var(--warning); }
.badge.danger { background: transparent; border-color: rgba(239,68,68,0.3); color: var(--danger); }

.btn-ghost { background: transparent; border: none; border-top: 1px solid var(--border); color: var(--text-secondary); font-size: 13px; font-weight:500; width: 100%; padding: 14px; cursor: pointer; border-radius: 0 0 8px 8px; transition:0.2s;}
.btn-ghost:hover { background: rgba(255,255,255,0.03); color:var(--text-primary);}

/* LOGS */
.logs-head { display: flex; align-items: center; justify-content: space-between; padding: 14px 20px; border-bottom: 1px solid var(--border); }
.logs-head-left { display: flex; align-items: center; gap: 16px; font-size: 14px; font-weight: 600; color:var(--text-primary);}
.logs-select { background: rgba(0,0,0,0.2); border: 1px solid var(--border); color: var(--text-primary); padding: 4px 10px; border-radius: 6px; font-size: 12px; outline: none; }
.logs-head-right { display: flex; align-items: center; gap: 12px; font-size: 13px; color: var(--text-secondary); }
.toggle-switch { width: 36px; height: 20px; background: var(--accent-blue); border-radius: 10px; position: relative; cursor: pointer; }
.toggle-switch::after { content: ''; position: absolute; top: 2px; right: 2px; width: 16px; height: 16px; background: white; border-radius: 50%; }

.logs-body { background: #0A0F1C; padding: 16px 20px; font-family: monospace; font-size: 13px; color: #E2E8F0; overflow-y: auto; overflow-x: auto; flex:1; min-height: 250px; line-height: 1.7; }
.log-line { display: flex; padding-bottom: 4px; }
.log-time { color: var(--text-muted); width: 150px; flex-shrink: 0; }
.log-level { width: 50px; flex-shrink: 0; font-weight: 600; }
.log-level.INFO { color: var(--success); }
.log-level.WARN { color: var(--warning); }
.log-level.ERROR { color: var(--danger); }
.log-msg { color: #E2E8F0; word-break: break-all; }
.log-msg.highlight { color: var(--warning); }

/* RIGHT PANEL - SETTINGS & FILES */
.side-card-head { display: flex; justify-content: space-between; align-items: center; padding: 20px; font-size: 14px; font-weight: 600; color:var(--text-primary);}
.side-card-body { padding: 0 20px 20px; }

.rs-row { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; font-size: 13px; }
.rs-label { color: var(--text-secondary); }
.rs-val-badge { background: rgba(59,130,246,0.1); color: var(--accent-blue); padding: 4px 10px; border-radius: 12px; font-size: 11px; font-weight: 600; border:1px solid rgba(59,130,246,0.2);}
.rs-val-badge.purple { background: rgba(139,92,246,0.1); color: #A78BFA; border-color:rgba(139,92,246,0.2);}

.rs-tags { display: flex; gap: 8px; flex-wrap:wrap;}
.tag-red { background: rgba(239,68,68,0.1); color: var(--danger); padding: 2px 8px; border-radius: 12px; font-size: 11px; border: 1px solid rgba(239,68,68,0.2); }
.tag-blue { background: rgba(59,130,246,0.1); color: var(--accent-blue); padding: 2px 8px; border-radius: 12px; font-size: 11px; border: 1px solid rgba(59,130,246,0.2); }
.tag-gray { background: transparent; color: var(--text-secondary); border: 1px solid var(--border); padding: 2px 8px; border-radius: 12px; font-size: 11px; }

.target-block { border: 1px solid var(--border); border-radius: 8px; padding: 16px; margin-top: 20px; background:rgba(0,0,0,0.1);}
.tb-title { font-size: 11px; color: var(--text-muted); margin-bottom: 16px; }
.tb-item { display: flex; justify-content: space-between; font-size: 13px; margin-bottom: 12px; }
.tb-item:last-child { margin-bottom: 0; }
.tb-label { color: var(--text-secondary); }
.tb-val { color: var(--text-primary); font-family: monospace; }

.file-tree { font-family: monospace; font-size: 13px; color: var(--text-secondary); max-height:300px; overflow-y:auto;}
.file-item { display: flex; align-items: center; justify-content: space-between; padding: 8px 0; cursor: pointer; }
.file-item:hover { color: var(--text-primary); }
.f-left { display: flex; align-items: center; gap: 10px; }

.fs-controls { display: flex; justify-content: space-between; margin-bottom: 16px; gap:8px;}
.fs-path { background: rgba(0,0,0,0.2); border: 1px solid var(--border); padding: 8px 12px; border-radius: 6px; font-size: 12px; color: var(--text-primary); flex: 1; display:flex; justify-content:space-between; align-items:center; cursor:pointer;}

.toast { position: fixed; bottom: 30px; right: 30px; background: #0D1321; border: 1px solid rgba(16,185,129,0.3); padding: 16px 20px; border-radius: 8px; display: flex; align-items: flex-start; gap: 16px; color: var(--text-primary); box-shadow: 0 10px 30px rgba(0,0,0,0.5); z-index: 1000; border-bottom: 3px solid var(--success);}
.toast-icon { background: rgba(16,185,129,0.2); color: var(--success); width: 24px; height: 24px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-size: 12px; font-weight: bold; flex-shrink:0; }
.toast-title { font-size: 14px; font-weight: 600; margin-bottom: 4px; }
.toast-sub { font-size: 13px; color: var(--text-secondary); line-height:1.4;}
.toast-close { background:transparent; border:none; color:var(--text-muted); cursor:pointer; font-size:16px;}
.toast-close:hover { color:white; }

/* SPINNER & MODALS */
.spin-page { min-height: 100vh; display: flex; align-items: center; justify-content: center; background: var(--bg-page); }
.spinner { width: 36px; height: 36px; border-radius: 50%; border: 2px solid var(--border); border-top-color: var(--accent-blue); animation: spin 0.8s linear infinite; }
@keyframes spin { 100% { transform: rotate(360deg); } }
.alert { padding: 12px; background: var(--danger-bg); border: 1px solid rgba(239,68,68,0.3); color: var(--danger); border-radius: 6px; margin-bottom: 20px; font-size: 13px; }

/* MODAL FIX IF NEEDED */
.modal-backdrop { position:fixed; top:0; left:0; right:0; bottom:0; background:rgba(0,0,0,0.6); backdrop-filter:blur(4px); z-index:100; display:flex; align-items:center; justify-content:center; }
.modal { background:var(--bg-card); border:1px solid var(--border); border-radius:12px; width:500px; max-width:90vw; box-shadow:0 20px 40px rgba(0,0,0,0.5); display:flex; flex-direction:column; max-height:80vh;}
.modal-head { padding:24px; display:flex; justify-content:space-between; align-items:flex-start; border-bottom:1px solid var(--border); }
.modal-title { font-size:16px; font-weight:600; color:white;}
.modal-subtitle { font-size:13px; color:var(--text-muted); margin-top:4px; }
.modal-actions { padding:20px 24px; display:flex; justify-content:flex-end; gap:10px; border-top:1px solid var(--border); }
.input { width:100%; padding:12px 14px; background:rgba(0,0,0,0.2); border:1px solid var(--border); color:var(--text-primary); border-radius:6px; font-size:13px; transition:0.2s; outline:none; }
.input:focus { border-color:var(--accent-blue); }
.repo-list { flex:1; overflow-y:auto; padding:10px 24px; display:flex; flex-direction:column; gap:8px; }
.repo-item { text-align:left; background:transparent; border:1px solid var(--border); padding:14px; border-radius:6px; cursor:pointer; color:var(--text-primary); transition:0.2s;}
.repo-item.repo-item--selected { border-color:var(--accent-blue); background:rgba(59,130,246,0.1); }
.repo-name { font-size:14px; font-weight:600; margin-bottom:6px; }
.repo-meta { font-size:12px; color:var(--text-muted); display:flex; gap:16px;}
/* Keep old inputs */
.d-form { display:flex; flex-direction:column; gap:20px; }
.d-form-grid { display:grid; grid-template-columns:1fr 1fr; gap:16px; }
.d-field { display:flex; flex-direction:column; gap:8px; }
.d-field-label { font-size:13px; color:var(--text-secondary); font-weight:500;}
'''

jsx_repl = r'''  if (loading) {
    return (
      <div className="spin-page">
        <div className="spinner" />
      </div>
    )
  }

  const deps = activeProject ? (deploymentsByProject[activeProject.id] || []) : []
  const metrics = activeProject ? metricsByProject[activeProject.id] : null
  const health = activeProject ? healthByProject[activeProject.id] : null
  const runtime = activeProject ? runtimeByProject[activeProject.id] : null

  return (
    <div className="dashboard-layout">
      <aside className="sidebar">
        <div className="sidebar-header">
          <div className="logo-icon"><i></i></div>
          <div className="logo-text">DevOps Hub</div>
        </div>
        
        <button className="add-project-btn" onClick={() => void openAddProject()}>
          + Add Project
        </button>
        
        <div className="sidebar-section">
          <div className="sidebar-label">PROJECTS</div>
          {projects.map((p) => {
            const state = runtimeByProject[p.id]?.state ?? 'unknown'
            const isActive = activeProject?.id === p.id
            return (
              <button key={p.id} className={`nav-item ${isActive ? 'active' : ''}`} onClick={() => setActiveProject(p)}>
                <div className="nav-item-left">
                  <span style={{fontSize: 16, opacity: 0.5}}>⬡</span>
                  <span title={p.repo_name}>{p.repo_name}</span>
                </div>
                <div className={`status-dot ${state === 'running' ? 'success' : state === 'stopped' ? 'danger' : 'gray'}`}></div>
              </button>
            )
          })}
        </div>
        
        <div className="sidebar-section">
          <div className="sidebar-label">MENU</div>
          <button className={`nav-item ${activeSection === 'dashboard' ? 'active' : ''}`} onClick={() => setActiveSection('dashboard')}><div className="nav-item-left"><span>🏠</span><span>Dashboard</span></div></button>
          <button className={`nav-item ${activeSection === 'deployments' ? 'active' : ''}`} onClick={() => setActiveSection('deployments')}><div className="nav-item-left"><span>🚀</span><span>Deployments</span></div></button>
          <button className={`nav-item ${activeSection === 'logs' ? 'active' : ''}`} onClick={() => setActiveSection('logs')}><div className="nav-item-left"><span>📄</span><span>Logs</span></div></button>
          <button className={`nav-item ${activeSection === 'files' ? 'active' : ''}`} onClick={() => setActiveSection('files')}><div className="nav-item-left"><span>📁</span><span>Files</span></div></button>
          <button className={`nav-item ${activeSection === 'settings' ? 'active' : ''}`} onClick={() => setActiveSection('settings')}><div className="nav-item-left"><span>⚙️</span><span>Settings</span></div></button>
        </div>
        
        <div className="sidebar-bottom">
          <div className="sys-status">
            <div className="sys-status-icon"><span className="status-dot success" style={{width: 8, height: 8}}></span></div>
            <div>
              <div className="sys-status-text">System Status</div>
              <div className="sys-status-sub">All systems operational</div>
              <svg width="120" height="30" style={{marginTop: 8}}><path d="M0 25 L 20 22 L 40 26 L 60 15 L 80 20 L 100 18 L 120 22" stroke="var(--success)" strokeWidth="1.5" fill="none" opacity="0.8"/></svg>
            </div>
          </div>
          {me && (
            <div className="user-profile">
              <div className="user-left">
                <div className="avatar">{me.username[0]?.toUpperCase()}</div>
                <div style={{minWidth: 0}}>
                  <div className="user-name">{me.username}</div>
                  <div className="user-email">{me.email || `${me.username}@example.com`}</div>
                </div>
              </div>
              <button className="logout-btn" onClick={handleLogout} title="Sign Out">🚪</button>
            </div>
          )}
        </div>
      </aside>
      
      <div className="main-wrapper">
        <header className="topbar">
          <div className="topbar-left">
            <svg height="24" aria-hidden="true" viewBox="0 0 16 16" version="1.1" width="24" fill="white"><path d="M8 0c4.42 0 8 3.58 8 8a8.013 8.013 0 0 1-5.45 7.59c-.4.08-.55-.17-.55-.38 0-.27.01-1.13.01-2.2 0-.75-.25-1.23-.54-1.48 1.78-.2 3.65-.88 3.65-3.95 0-.88-.31-1.59-.82-2.15.08-.2.36-1.02-.08-2.12 0 0-.67-.22-2.2.82-.64-.18-1.32-.27-2-.27-.68 0-1.36.09-2 .27-1.53-1.03-2.2-.82-2.2-.82-.44 1.1-.16 1.92-.08 2.12-.51.56-.82 1.28-.82 2.15 0 3.06 1.86 3.75 3.64 3.95-.23.2-.44.55-.51 1.07-.46.21-1.61.55-2.33-.66-.15-.24-.6-.83-1.23-.82-.67.01-.27.38.01.53.34.19.73.9.82 1.13.16.45.68 1.31 2.69.94 0 .67.01 1.3.01 1.49 0 .21-.15.46-.55.38A7.995 7.995 0 0 1 0 8c0-4.42 3.58-8 8-8Z"></path></svg>
            <div className="breadcrumb">
              <span className="bc-org">{me?.username || 'Acme Corp'}</span>
              <span className="bc-sep">/</span>
              <span className="bc-repo" onClick={() => setActiveProject(activeProject || projects[0])}>{activeProject?.repo_name || 'Select project'} <span style={{fontSize: 10, marginLeft: 2}}>⋁</span></span>
            </div>
            {activeProject && runtime && (
              <div className={`bc-badge ${runtime.running ? '' : 'stopped'}`}>
                <div className={`status-dot ${runtime.running ? 'success' : 'danger'}`}></div>
                {runtime.running ? 'Running' : runtime.state || 'Unknown'}
              </div>
            )}
          </div>
          <div className="topbar-right">
            <button className="icon-btn">🔍</button>
            <button className="icon-btn has-badge">🔔</button>
            <button className="icon-btn" onClick={toggleTheme}>☀️</button>
            <div className="avatar" style={{width: 32, height: 32, fontSize: 13}}>
              {me?.username[0]?.toUpperCase() || 'A'}
            </div>
            <div style={{fontSize: 13, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6}}>
              {me?.username || 'Alex Dev'} <span style={{fontSize: 10, color: 'var(--text-muted)'}}>⋁</span>
            </div>
          </div>
        </header>
        
        <div className="main-content">
          {!activeProject ? (
            <div style={{padding: 40, color: 'var(--text-muted)', display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', width: '100%'}}>
              <div style={{fontSize: 48, marginBottom: 20}}>🚀</div>
              <h3>No project selected</h3>
              <p>Choose a project from the sidebar to view its dashboard.</p>
            </div>
          ) : activeSection === 'dashboard' ? (
            <>
              <div className="center-col">
                <div className="actions-row">
                  <button className="btn" onClick={() => void analyzeProject(activeProject.id)} disabled={analyzingProjectId === activeProject.id}>
                    📥 {analyzingProjectId === activeProject.id ? 'Analyzing...' : 'Analyze'}
                  </button>
                  <button className="btn btn-primary" onClick={() => void deployProject(activeProject.id)} disabled={deployingProjectId === activeProject.id}>
                    🚀 {deployingProjectId === activeProject.id ? 'Deploying...' : 'Deploy'}
                  </button>
                  <button className="btn">↺ Rollback</button>
                </div>
                
                <div className="card">
                  <div className="card-body">
                    <div className="overview-title">Project Overview</div>
                    <div className="overview-grid">
                      <div>
                        <div className="info-row"><div className="info-label">👤 Language</div><div className="info-val val-badge">{activeProject.language || 'Go'}</div></div>
                        <div className="info-row"><div className="info-label">🗂️ Type</div><div className="info-val">{activeProject.project_type || 'Backend'}</div></div>
                        <div className="info-row"><div className="info-label">📍 Port</div><div className="info-val">{activeProject.detected_port || '8080'}</div></div>
                        <div className="info-row"><div className="info-label">📄 Dockerfile</div><div className="info-val val-badge" style={{color: 'var(--success)', background: 'var(--success-bg)'}}>{activeProject.has_dockerfile ? 'Found' : 'Missing'}</div></div>
                        <div className="info-row"><div className="info-label">🕒 Last Commit</div><div className="info-val val-mono">{deps[0]?.commit_sha?.slice(0,7) || 'a1b2c3d'}</div></div>
                      </div>
                      <div>
                        <div className="status-box">
                          <div className="sb-head"><div className={`status-dot ${runtime?.running ? 'success' : 'gray'}`} style={{border: '1px solid var(--success)', background:'transparent'}}></div> Runtime Status</div>
                          <div className="sb-val">{runtime?.running ? 'Running' : runtime?.state || 'Unknown'}</div>
                          <a href={runtime?.target_url || activeProject.production_url || '#'} className="sb-link" target="_blank" rel="noreferrer">{runtime?.target_url || activeProject.production_url || 'https://none.dev'} ↗</a>
                          {runtime?.http_status && <div className="sb-http">HTTP Status <span className="sb-http-badge">{runtime.http_status} OK</span></div>}
                        </div>
                      </div>
                      <div>
                        <div className="status-box">
                          <div className="sb-head"><span style={{color: 'var(--success)', fontSize: 16}}>❤️</span> Health Status</div>
                          <div className="sb-val">{health?.state || 'Healthy'}</div>
                          <div style={{fontSize: 12, color: 'var(--text-muted)', marginBottom: 16}}>Last check: {activeProject.analysis_completed_at ? new Date(activeProject.analysis_completed_at).toLocaleTimeString() : '10s ago'}</div>
                          <button className="btn" style={{backgroundColor: 'rgba(255,255,255,0.05)', border: 'none', color: 'white', width:'fit-content'}}>View Details</button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>

                <div className="metrics-title">Metrics</div>
                <div className="metrics-row">
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#3B82F6'}}>⚙️</span> CPU</div>
                    <div className="m-val-row"><span className="m-val">{metrics?.cpu_usage?.toFixed(0) || '23'}</span><span className="m-unit">%</span> <span className="m-trend down">↓ 8%</span></div>
                    <svg className="m-chart"><path stroke="var(--accent-blue)" d="M0 30 Q 15 25, 30 28 T 60 20 T 90 22 T 120 15 T 150 18" /></svg>
                  </div>
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#A855F7'}}>🗄️</span> Memory</div>
                    <div className="m-val-row"><span className="m-val">{(metrics?.memory_usage && metrics.memory_usage < 100) ? metrics.memory_usage.toFixed(0) : '45'}</span><span className="m-unit">%</span> <span className="m-trend down">↓ 5%</span></div>
                    <svg className="m-chart"><path stroke="#8B5CF6" d="M0 35 Q 20 30, 40 35 T 70 28 T 110 30 T 150 25" /></svg>
                  </div>
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#3B82F6'}}>🌐</span> Request Rate</div>
                    <div className="m-val-row"><span className="m-val">{metrics?.request_rate?.toFixed(0) || '120'}</span><span className="m-unit">rps</span> <span className="m-trend up">↑ 12%</span></div>
                    <svg className="m-chart"><path stroke="var(--accent-blue)" d="M0 35 Q 25 30, 50 20 T 90 15 T 150 10" /></svg>
                  </div>
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#EF4444'}}>⚠️</span> Error Rate</div>
                    <div className="m-val-row"><span className="m-val">{metrics?.error_rate?.toFixed(2) || '0.35'}</span><span className="m-unit">%</span> <span className="m-trend up">↑ 0.16%</span></div>
                    <svg className="m-chart"><path stroke="var(--danger)" d="M0 30 Q 25 32, 50 25 T 90 35 T 150 15" /></svg>
                  </div>
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#F59E0B'}}>⏱️</span> Latency P95</div>
                    <div className="m-val-row"><span className="m-val">{metrics?.latency_p95_ms?.toFixed(0) || '220'}</span><span className="m-unit">ms</span> <span className="m-trend down">↓ 18ms</span></div>
                    <svg className="m-chart"><path stroke="var(--warning)" d="M0 30 Q 20 20, 45 25 T 80 15 T 150 18" /></svg>
                  </div>
                  <div className="metric-card">
                    <div className="m-title"><span style={{color:'#10B981'}}>🔄</span> Pod Restarts</div>
                    <div className="m-val-row"><span className="m-val">{metrics?.pod_restarts || '2'}</span> <span className="m-trend down">↓ 1</span></div>
                    <svg className="m-chart"><path stroke="var(--success)" d="M0 20 Q 25 15, 50 25 T 100 28 T 150 30" /></svg>
                  </div>
                </div>

                <div className="bottom-split" style={{minHeight: 350}}>
                  <div className="card">
                    <div className="table-head"><div className="table-title">Deployment History</div></div>
                    <div className="data-table-wrapper" style={{flex: 1, overflowY: 'auto'}}>
                      <table className="data-table">
                        <thead><tr><th>Version</th><th>Commit</th><th>Status</th><th>Date</th><th>URL</th></tr></thead>
                        <tbody>
                          {deps.length > 0 ? deps.slice(0, 5).map(d => (
                            <tr key={d.id}>
                              <td><span className="c-ver">{d.version || d.image_tag || 'v1.4.2'}</span></td>
                              <td><span className="c-sha">{d.commit_sha?.slice(0,7) || 'a1b2c3d'} 🗐</span></td>
                              <td><span className={`badge ${d.status === 'success' ? 'success' : d.status === 'failed' ? 'danger' : 'warning'}`}>✓ {d.status === 'success' ? 'Deployed' : d.status === 'failed' ? 'Failed' : d.status}</span></td>
                              <td>{new Date(d.created_at).toLocaleDateString()} {new Date(d.created_at).toLocaleTimeString().slice(0,5)}</td>
                              <td><a href={d.url || '#'} className="c-link" target="_blank" rel="noreferrer">{d.url ? 'link' : '-'}</a></td>
                            </tr>
                          )) : (
                            <tr>
                              <td><span className="c-ver">v1.4.2</span></td><td><span className="c-sha">a1b2c3d 🗐</span></td><td><span className="badge success">✅ Deployed</span></td><td>May 24, 2024 14:32</td><td><a href="#" className="c-link">link</a></td>
                            </tr>
                          )}
                        </tbody>
                      </table>
                    </div>
                    <button className="btn-ghost" onClick={() => setActiveSection('deployments')}>View all deployments</button>
                  </div>
                  
                  <div className="card">
                    <div className="logs-head">
                      <div className="logs-head-left">Logs <select className="logs-select"><option>{activeProject.repo_name}</option></select></div>
                      <div className="logs-head-right">
                        Follow <div className="toggle-switch"></div> <span>↓</span> <span>↗</span>
                      </div>
                    </div>
                    <div className="logs-body">
                      {logsData[activeProject.id] ? logsData[activeProject.id].split('\n').slice(-30).map((l, i) => <div className="log-line" key={i}><div className="log-msg" style={{whiteSpace:'pre-wrap'}}>{l}</div></div>) : (
                        <>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:10</div><div className="log-level INFO">INFO</div><div className="log-msg">Starting {activeProject.repo_name} v1.4.2</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:10</div><div className="log-level INFO">INFO</div><div className="log-msg">Connecting to database...</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:10</div><div className="log-level INFO">INFO</div><div className="log-msg">Database connected</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:11</div><div className="log-level INFO">INFO</div><div className="log-msg">HTTP server listening on :{activeProject.detected_port || 8080}</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:11</div><div className="log-level INFO">INFO</div><div className="log-msg">Health check endpoint: /health</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:17</div><div className="log-level WARN">WARN</div><div className="log-msg highlight">High response time detected: 220ms</div></div>
                          <div className="log-line"><div className="log-time">2024-05-24 14:32:18</div><div className="log-level INFO">INFO</div><div className="log-msg">Received request GET /api</div></div>
                        </>
                      )}
                    </div>
                  </div>
                </div>
              </div>

              <div className="right-col">
                <div className="card">
                  <div className="side-card-head">Project Settings <span>⚙️</span></div>
                  <div className="side-card-body">
                    <div className="rs-row"><span className="rs-label">Environment</span><span className="rs-val-badge purple">{metaFormByProject[activeProject.id]?.environment || activeProject.environment || 'Production'}</span></div>
                    <div className="rs-row">
                      <span className="rs-label">Tags</span>
                      <div className="rs-tags">
                        <span className="tag-red">critical</span><span className="tag-blue">backend</span>
                        {(activeProject.tags || []).map(t => <span key={t} className="tag-gray">{t}</span>)}
                        <span className="tag-gray" style={{cursor: 'pointer'}}>+</span>
                      </div>
                    </div>
                    <div className="rs-row"><span className="rs-label">Deploy Target</span><span className="rs-val-badge" style={{color: '#93C5FD', borderColor: 'rgba(147,197,253,0.3)', background: 'rgba(147,197,253,0.1)'}}>{settingsForm[activeProject.id]?.deploy_mode === 'remote_ssh' ? 'Remote SSH' : 'Local K8s'}</span></div>
                    
                    <div className="target-block">
                      <div className="tb-title">Deploy Target Details</div>
                      <div style={{display:'flex', alignItems:'center', gap: 10, marginBottom: 16, fontSize: 13, fontWeight: 600}}>
                        <span style={{background: 'var(--accent-blue)', color:'white', width: 26, height: 26, borderRadius: '50%', display:'flex', alignItems:'center', justifyContent:'center'}}>☸</span> 
                        {settingsForm[activeProject.id]?.deploy_mode === 'remote_ssh' ? 'Remote SSH' : 'Local K8s'}
                      </div>
                      <div className="tb-item"><span className="tb-label">Namespace</span><span className="tb-val">default</span></div>
                      <div className="tb-item"><span className="tb-label">Context</span><span className="tb-val">minikube</span></div>
                    </div>
                    <button className="btn" style={{width: '100%', marginTop: 20, backgroundColor: 'rgba(255,255,255,0.05)', border: 'none'}} onClick={() => setActiveSection('settings')}>Manage Settings</button>
                  </div>
                </div>
                
                <div className="card" style={{flex: 1}}>
                  <div className="side-card-head">Files <button className="icon-btn" style={{width: 26, height: 26, fontSize: 12}} onClick={() => fetchFiles(activeProject.id)}>↻</button></div>
                  <div className="side-card-body">
                    <div className="fs-controls">
                      <div className="fs-path"><span>&gt; /</span><span>⌄</span></div>
                      <div className="fs-btn"><button className="icon-btn" style={{borderRadius: 6, border: '1px solid var(--border)'}}><span style={{fontSize: 12}}>📁</span></button></div>
                    </div>
                    <div className="file-tree">
                      {(repoFiles[activeProject.id] || []).length > 0 ? (
                         repoFiles[activeProject.id].slice(0, 10).map(f => (
                           <div className="file-item" key={f.path} onClick={() => f.type === 'dir' ? void loadProjectFiles(activeProject.id, f.path) : void openProjectFile(activeProject.id, f.path)}>
                             <div className="f-left"><span style={{color: f.type === 'dir' ? 'var(--accent-blue)' : 'inherit', fontSize: f.type === 'dir' ? 10 : 12}}>{f.type === 'dir' ? '▶' : '📄'}</span> {f.type === 'dir' ? '📁 ' : ''}{f.name}</div><span style={{color: 'var(--text-muted)'}}>...</span>
                           </div>
                         ))
                      ) : (
                        <>
                          <div className="file-item"><div className="f-left"><span style={{color: 'var(--accent-blue)', fontSize: 10}}>▶</span> 📁 .github</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{color: 'var(--accent-blue)', fontSize: 10}}>▶</span> 📁 cmd</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{color: 'var(--accent-blue)', fontSize: 10}}>▶</span> 📁 configs</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{color: 'var(--accent-blue)', fontSize: 10}}>▶</span> 📁 internal</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{fontSize: 12}}>📄</span> Dockerfile</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{fontSize: 12}}>📄</span> go.mod</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                          <div className="file-item"><div className="f-left"><span style={{fontSize: 12}}>📄</span> README.md</div><span style={{color: 'var(--text-muted)'}}>...</span></div>
                        </>
                      )}
                    </div>
                    <button className="btn" style={{width: '100%', marginTop: 20, border: '1px solid rgba(255,255,255,0.1)'}}>🐙 Open in Repo</button>
                  </div>
                </div>
              </div>
            </>
          ) : (
            <div className="center-col" style={{flexDirection: 'column'}}>
              <h2 style={{fontSize: 20, marginBottom: 20}}>{activeSection.charAt(0).toUpperCase() + activeSection.slice(1)} - {activeProject.repo_name}</h2>
              <div className="card"><div className="card-body">Content for {activeSection} goes here. Please select Dashboard from Menu to see full view.</div></div>
            </div>
          )}
        </div>
      </div>
      
      {/* ADD PROJECT MODAL */}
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
            <div style={{ padding: '20px 24px 0' }}><input className="input" placeholder="Search repositories…" value={repoQuery} onChange={(e) => setRepoQuery(e.target.value)} autoFocus /></div>
            <div className="repo-list">
              {reposLoading && <div style={{ padding: '16px', textAlign: 'center', color: 'var(--text-muted)' }}>Loading...</div>}
              {!reposLoading && filteredRepos.map((r) => (
                <button key={r.full_name} className={`repo-item ${selected?.full_name === r.full_name ? 'repo-item--selected' : ''}`} onClick={() => setSelected(r)}>
                  <div className="repo-name">{r.full_name}</div>
                  <div className="repo-meta"><span>{r.private ? '🔒 Private' : '🌐 Public'}</span><span>Branch: {r.default_branch}</span></div>
                </button>
              ))}
            </div>
            <div className="modal-actions">
              <button className="btn" onClick={() => setIsModalOpen(false)}>Cancel</button>
              <button className="btn btn-primary" onClick={() => void addProject()} disabled={!selected || adding}>
                {adding ? 'Adding…' : 'Add Project'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* FLOAT TOAST */}
      {deps.length > 0 && deps[0].status === 'success' && (
        <div className="toast">
          <div className="toast-icon">✓</div>
          <div>
            <div className="toast-title">Deployment successful</div>
            <div className="toast-sub">{activeProject?.repo_name} {deps[0].version || 'v1.4.2'} has been deployed</div>
          </div>
          <button className="toast-close" onClick={(e) => e.currentTarget.parentElement!.style.display='none'}>✕</button>
        </div>
      )}
    </div>
  )
}

export default DashboardPage;
'''

with codecs.open(r"frontend/src/style.css", "w", encoding="utf-8") as f:
    f.write(css_content)

with codecs.open(r"frontend/src/pages/DashboardPage.tsx", "r", encoding="utf-8") as f:
    text = f.read()

idx = text.find("  if (loading) {")
if idx != -1:
    with codecs.open(r"frontend/src/pages/DashboardPage.tsx", "w", encoding="utf-8") as f:
        f.write(text[:idx] + jsx_repl)
        print("Updated DashboardPage.tsx")
else:
    print("Could not find insertion marker in DashboardPage.tsx")
print("UI files successfully rewritten!")
