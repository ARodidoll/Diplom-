const fs = require('fs');
let code = fs.readFileSync('src/pages/DashboardPage.tsx', 'utf8');

const returnStart = code.lastIndexOf('return (\\n    <div className="bento-root">');

const correctJSX = \const activeProject = projects.find(p => p.id === activeProjectId);
  
  return (
    <div className="bento-root">
      {/* SIDEBAR */}
      <div className="bento-sidebar">
        <div className="bento-side-glass" style={{ display: 'flex', flexDirection: 'column', gap: '24px' }}>
          <div className="bento-flex-row">
            <div className="bento-logo">D</div>
            <div>
              <div style={{ fontWeight: 800, fontSize: '1.2rem', letterSpacing: '-0.02em' }}>Deploify</div>
              <div className="t-subtitle" style={{ fontSize: '0.8rem' }}>2026 EDITION</div>
            </div>
          </div>
          
          <button className="bento-btn primary" onClick={() => openAddProject()} style={{ width: '100%' }}>
            + New Project
          </button>

          <div style={{ marginTop: '16px', display: 'flex', flexDirection: 'column', gap: '4px' }}>
            <div className="t-subtitle" style={{ fontSize: '0.75rem', paddingLeft: '8px', marginBottom: '8px', letterSpacing: '0.1em' }}>PROJECTS</div>
            {projects.map((p) => (
              <div 
                key={p.id} 
                className={\\\ento-project-item \\\\}
                onClick={() => setActiveProjectId(p.id)}
              >
                <div style={{ width: 8, height: 8, borderRadius: '50%', background: p.deploy_mode ? 'var(--2026-accent)' : '#444' }} />
                <div style={{ fontWeight: 600, flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{p.repo_name}</div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* MAIN */}
      <div className="bento-main">
        {/* HEADER PILL */}
        <div className="bento-header-pill">
          <div className="bento-flex-row">
            <span style={{ fontSize: '1.4rem' }}>?</span>
            <span style={{ fontWeight: 700, letterSpacing: '-0.01em' }}>Welcome back, {me?.username || 'User'}</span>
          </div>
          <div className="bento-flex-row">
            <button className="bento-btn-sm" onClick={toggleTheme} title="Toggle Theme">
               {dark ? '?? Light Mode' : '?? Dark Mode'}
            </button>
            <button className="bento-btn-sm" onClick={logout}>Sign Out</button>
          </div>
        </div>

        {error && (
          <div style={{ padding: '16px 24px', background: 'rgba(255,50,50,0.1)', color: '#ff5555', borderRadius: '16px', border: '1px solid rgba(255,50,50,0.2)' }}>
            ?? {error}
          </div>
        )}

        {/* CONTENT */}
        {!activeProject ? (
          <div className="bento-panel" style={{ flex: 1, alignItems: 'center', justifyContent: 'center', textAlign: 'center' }}>
            <div style={{ fontSize: '4rem', marginBottom: '16px' }}>??</div>
            <h2 className="t-h1 t-gradient" style={{ fontSize: '3rem' }}>Select a Project</h2>
            <p className="t-subtitle" style={{ maxWidth: '400px', marginTop: '16px' }}>
              Choose a project from the sidebar or create a new one to deploy instantly using our 2026 spatial engine.
            </p>
          </div>
        ) : (
          <>
            {/* HERO PANEL */}
            <div className="bento-panel">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <div>
                  <h1 className="t-h1">{activeProject.repo_name}</h1>
                  <div className="t-subtitle" style={{ marginTop: '12px', display: 'flex', gap: '12px', alignItems: 'center' }}>
                    <span style={{ padding: '4px 12px', background: 'rgba(255,255,255,0.05)', borderRadius: '100px', border: '1px solid rgba(255,255,255,0.05)' }}>
                      {activeProject.repo_url}
                    </span>
                  </div>
                </div>
                <div>
                   <button className="bento-btn-sm" onClick={() => void deleteProject(activeProject.id)} style={{ color: '#ff4444', borderColor: 'rgba(255,50,50,0.2)' }}>
                     Delete Project
                   </button>
                </div>
              </div>
              
              <div className="bento-grid-3">
                <div className="bento-stat-card">
                  <div className="bento-stat-val">{(deploymentsByProject[activeProject.id] || []).length}</div>
                  <div className="bento-stat-label">Deployments</div>
                </div>
                <div className="bento-stat-card">
                  <div className="bento-stat-val" style={{ fontSize: '2rem', display: 'flex', alignItems: 'center', justifyContent: 'center', height: '48px' }}>
                    {activeProject.created_at ? new Date(activeProject.created_at).toLocaleDateString() : '—'}
                  </div>
                  <div className="bento-stat-label">Created</div>
                </div>
                <div className="bento-stat-card" style={{ padding: 0, overflow: 'hidden', display: 'flex', border: 'none', background: 'none' }}>
                   <button 
                     className="bento-btn primary" 
                     onClick={() => { void analyzeProject(activeProject.id); void deployProject(activeProject.id); }} 
                     disabled={deployingProjectId === activeProject.id || analyzingProjectId === activeProject.id} 
                     style={{ flex: 1, borderRadius: 'var(--2026-radius-sm)', fontSize: '1.4rem' }}
                   >
                      {deployingProjectId === activeProject.id || analyzingProjectId === activeProject.id ? '?? Deploying...' : '?? Deploy Now'}
                   </button>
                </div>
              </div>
            </div>

            {/* SECOND ROW */}
            <div className="bento-grid-2">
              <div className="bento-panel" style={{ padding: '32px' }}>
                <h3 className="t-h3">Deploy Target</h3>
                <div className="bento-grid-2">
                  <div 
                    className={\\\ento-action-card \\\\}
                    onClick={() => updateServerForm(activeProject.id, { deploy_mode: 'local_k8s' })}
                  >
                    <div style={{ fontSize: '2.5rem', marginBottom: '12px' }}>??</div>
                    <div style={{ fontWeight: 800, fontSize: '1.2rem' }}>Local K8s</div>
                    <div className="t-subtitle" style={{ fontSize: '0.85rem', marginTop: '8px', lineHeight: 1.4 }}>Automated local cluster deployments.</div>
                  </div>
                  <div 
                    className={\\\ento-action-card \\\\}
                    onClick={() => updateServerForm(activeProject.id, { deploy_mode: 'remote_ssh' })}
                  >
                    <div style={{ fontSize: '2.5rem', marginBottom: '12px' }}>???</div>
                    <div style={{ fontWeight: 800, fontSize: '1.2rem' }}>Remote SSH</div>
                    <div className="t-subtitle" style={{ fontSize: '0.85rem', marginTop: '8px', lineHeight: 1.4 }}>Deploy directly via SSH server.</div>
                  </div>
                </div>
              </div>

              <div className="bento-panel" style={{ padding: '32px' }}>
                <h3 className="t-h3">Settings Overview</h3>
                <div style={{ display: 'flex', flexDirection: 'column', height: '100%' }}>
                   <label className="bento-stat-label" style={{ display: 'block', marginBottom: '12px' }}>Subdirectory Context</label>
                   <input 
                     className="bento-input" 
                     type="text" 
                     value={serverFormByProject[activeProject.id]?.app_dir || ''} 
                     onChange={(e) => updateServerForm(activeProject.id, { app_dir: e.target.value })} 
                     placeholder="e.g. backend/ or ./"
                   />
                   <div style={{ flex: 1 }}></div>
                   <button 
                     className="bento-btn" 
                     onClick={() => void saveDeployTarget(activeProject.id)} 
                     disabled={savingTargetProjectId === activeProject.id}
                     style={{ width: '100%' }}
                   >
                     {savingTargetProjectId === activeProject.id ? 'Saving...' : 'Save Configuration'}
                   </button>
                </div>
              </div>
            </div>

            {/* BOTTOM ROW */}
            <div className="bento-grid-2">
               <div className="bento-panel" style={{ padding: '32px' }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '24px' }}>
                    <h3 className="t-h3" style={{ margin: 0 }}>Terminal Logs</h3>
                    <button className="bento-btn-sm" onClick={() => void loadProjectLogs(activeProject.id)}>Refresh</button>
                  </div>
                  <div className="bento-logs">
                    {loadingLogsProjectId === activeProject.id ? '[ SYSTEM ] Connecting to stream...' : (logsByProject[activeProject.id] || '[ SYSTEM ] No logs available.')}
                  </div>
               </div>
               
               <div className="bento-panel" style={{ padding: '32px' }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '24px' }}>
                    <h3 className="t-h3" style={{ margin: 0 }}>Project Structure</h3>
                    <button className="bento-btn-sm" onClick={() => void loadProjectFiles(activeProject.id)}>Scan</button>
                  </div>
                  <div style={{ maxHeight: '300px', overflowY: 'auto', display: 'flex', flexDirection: 'column', paddingRight: '8px', gap: '4px' }}>
                    {loadingFilesProjectId === activeProject.id && <div className="t-subtitle">Computing file tree...</div>}
                    {!loadingFilesProjectId && (!filesByProject[activeProject.id] || filesByProject[activeProject.id].length === 0) && (
                      <div className="t-subtitle">Data not fetched. Initialize scan.</div>
                    )}
                    {(filesByProject[activeProject.id] || []).map((f) => (
                      <div key={f.path} className="bento-file-item" onClick={() => void openProjectFile(activeProject.id, f.path)}>
                        <span style={{ fontSize: '1.2rem', opacity: 0.8 }}>{f.is_dir ? '??' : '??'}</span>
                        <span style={{ fontWeight: 600, fontFamily: 'monospace', fontSize: '0.9rem' }}>{f.path}</span>
                      </div>
                    ))}
                  </div>
               </div>
            </div>
            
            {/* SPACING */}
            <div style={{ height: '40px', flexShrink: 0 }}></div>
          </>
        )}
      </div>

      {/* MODAL */}
      {isModalOpen && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.8)', backdropFilter: 'blur(40px)', zIndex: 1000, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
          <div className="bento-panel" style={{ width: '480px', padding: '40px', maxHeight: '80vh', overflowY: 'auto' }}>
            <h2 className="t-h1" style={{ fontSize: '2rem', marginBottom: '8px' }}>Launch Project</h2>
            <p className="t-subtitle" style={{ marginBottom: '32px' }}>Select repository from GitHub.</p>
            
            <input 
              className="bento-input" 
              placeholder="Search repositories..." 
              value={repoQuery} 
              onChange={(e) => setRepoQuery(e.target.value)} 
            />
            
            {reposLoading ? (
              <div className="t-subtitle">Loading repos...</div>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: '8px', maxHeight: '200px', overflowY: 'auto', marginBottom: '16px' }}>
                {filteredRepos.map((r) => (
                   <div 
                     key={r.full_name} 
                     className={\\\ento-file-item \\\\}
                     style={{ background: selected?.full_name === r.full_name ? 'rgba(0,242,254,0.1)' : 'transparent', border: selected?.full_name === r.full_name ? '1px solid var(--2026-accent)' : '1px solid transparent' }}
                     onClick={() => setSelected(r)}
                   >
                     {r.name}
                   </div>
                ))}
              </div>
            )}
            
            <div className="bento-flex-row" style={{ marginTop: '24px', justifyContent: 'flex-end', gap: '16px' }}>
              <button className="bento-btn" onClick={() => setIsModalOpen(false)}>Discard</button>
              <button className="bento-btn primary" onClick={addProject} disabled={adding || !selected}>
                {adding ? 'Initializing...' : 'Initialize Project'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
\

const beforeReturn = code.substring(0, returnStart);
fs.writeFileSync('src/pages/DashboardPage.tsx', beforeReturn + correctJSX);
console.log('JSX injected');
