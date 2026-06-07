const DEFAULT_API = "http://localhost:8081"
const DEFAULT_WEB = "http://localhost:5173"
const POLL_MS = 12_000

const $ = (id) => document.getElementById(id)

const state = {
  apiBaseUrl: DEFAULT_API,
  webBaseUrl: DEFAULT_WEB,
  me: null,
  projects: [],
  projectId: "",
  logsRaw: "",
  timer: null,
}

function toast(text, ok = true) {
  const el = $("toast")
  el.textContent = text
  el.className = `toast ${ok ? "toast--ok" : "toast--err"}`
  el.classList.remove("hidden")
  clearTimeout(toast._t)
  toast._t = setTimeout(() => el.classList.add("hidden"), 3200)
}

async function settings() {
  const sync = await chrome.storage.sync.get({
    apiBaseUrl: DEFAULT_API,
    webBaseUrl: DEFAULT_WEB,
  })
  const local = await chrome.storage.local.get({ selectedProjectId: "" })
  return {
    apiBaseUrl: String(sync.apiBaseUrl || DEFAULT_API).replace(/\/$/, ""),
    webBaseUrl: String(sync.webBaseUrl || DEFAULT_WEB).replace(/\/$/, ""),
    projectId: String(local.selectedProjectId || ""),
  }
}

async function api(path, options = {}) {
  const res = await fetch(`${state.apiBaseUrl}${path}`, {
    method: options.method || "GET",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: options.body ? JSON.stringify(options.body) : undefined,
  })
  if (res.status === 401) {
    const e = new Error("unauthorized")
    e.code = "unauthorized"
    throw e
  }
  if (!res.ok) {
    let detail = `HTTP ${res.status}`
    try {
      const j = await res.json()
      detail = j.detail || j.error || detail
    } catch {
      /* ignore */
    }
    const e = new Error(detail)
    e.code = "request_failed"
    throw e
  }
  const ct = res.headers.get("content-type") || ""
  if (!ct.includes("application/json")) return null
  return res.json()
}

function renderRuntime(runtime) {
  const pill = $("runtimePill")
  const val = $("runtimeVal")
  const running = Boolean(runtime?.running)
  const st = running ? "running" : runtime?.state || "unknown"
  val.textContent = st
  pill.classList.remove("pill--ok", "pill--bad", "pill--warn")
  if (running) pill.classList.add("pill--ok")
  else if (st === "stopped" || st === "failed") pill.classList.add("pill--bad")
  else pill.classList.add("pill--warn")
}

function renderDeploy(deployments) {
  const pill = $("deployPill")
  const val = $("deployVal")
  const last = Array.isArray(deployments) ? deployments[0] : null
  if (!last) {
    val.textContent = "none"
    pill.classList.remove("pill--ok", "pill--bad")
    return
  }
  const label = `${last.status || "?"}${last.health_status ? ` · ${last.health_status}` : ""}`
  val.textContent = label
  pill.classList.remove("pill--ok", "pill--bad", "pill--warn")
  if (last.status === "success" || last.health_status === "healthy") pill.classList.add("pill--ok")
  else if (last.status === "failed") pill.classList.add("pill--bad")
  else pill.classList.add("pill--warn")
}

function renderMetrics(m) {
  $("cpuVal").textContent = `${Number(m?.cpu_usage || 0).toFixed(0)}%`
  $("ramVal").textContent = `${Number(m?.memory_usage || 0).toFixed(0)}%`
  $("restartVal").textContent = String(Number(m?.pod_restarts || 0))
}

function renderLogs(payload) {
  state.logsRaw = String(payload?.logs || payload?.message || "").trim()
  const box = $("logsBox")
  if (!state.logsRaw) {
    box.textContent = "No logs yet."
    return
  }
  const lines = state.logsRaw.split(/\r?\n/).slice(-40)
  box.innerHTML = ""
  for (const line of lines) {
    const span = document.createElement("span")
    span.className = "log-line"
    const low = line.toLowerCase()
    if (/error|fail|exception/.test(low)) span.className += " err"
    else if (/warn/.test(low)) span.className += " warn"
    span.textContent = line + "\n"
    box.appendChild(span)
  }
  box.scrollTop = box.scrollHeight
}

function fillProjects() {
  const sel = $("projectSelect")
  sel.innerHTML = ""
  if (!state.projects.length) {
    const o = document.createElement("option")
    o.value = ""
    o.textContent = "No projects — create in dashboard"
    sel.appendChild(o)
    return
  }
  for (const p of state.projects) {
    const o = document.createElement("option")
    o.value = p.id
    o.textContent = p.repo_name || p.id
    if (p.id === state.projectId) o.selected = true
    sel.appendChild(o)
  }
}

function showLoggedIn(on) {
  $("authBlock").classList.toggle("hidden", on)
  $("workBlock").classList.toggle("hidden", !on)
}

async function loadProject() {
  const id = state.projectId
  if (!id) return
  await chrome.storage.local.set({ selectedProjectId: id })
  const [runtime, metrics, deployments, logs] = await Promise.all([
    api(`/api/projects/${id}/runtime`),
    api(`/api/projects/${id}/metrics?limit=10`),
    api(`/api/projects/${id}/deployments`),
    api(`/api/projects/${id}/logs`),
  ])
  renderRuntime(runtime)
  renderMetrics(metrics)
  renderDeploy(deployments)
  renderLogs(logs)
}

async function refreshAll() {
  try {
    state.me = await api("/api/me")
    state.projects = (await api("/api/projects")) || []
    if (!state.projectId && state.projects[0]) state.projectId = state.projects[0].id
    if (state.projectId && !state.projects.some((p) => p.id === state.projectId)) {
      state.projectId = state.projects[0]?.id || ""
    }
    const name = state.me?.username || state.me?.email || "user"
    $("userLine").textContent = name
    showLoggedIn(true)
    fillProjects()
    await loadProject()
  } catch (err) {
    showLoggedIn(false)
    $("userLine").textContent =
      err?.code === "unauthorized" ? "Not signed in" : "Backend unavailable"
    if (err?.code !== "unauthorized") toast(String(err.message || err), false)
  }
}

async function runDeploy() {
  const id = state.projectId
  if (!id) return
  const btn = $("deployBtn")
  btn.disabled = true
  btn.textContent = "Deploying…"
  try {
    const before = await api(`/api/projects/${id}/deployments`)
    const baseline = Array.isArray(before) && before[0]?.id ? String(before[0].id) : ""
    await api(`/api/projects/${id}/deploy`, { method: "POST" })
    const project = state.projects.find((p) => p.id === id)
    chrome.runtime.sendMessage({
      type: "watchDeployCompletion",
      projectId: id,
      projectName: project?.repo_name || "Project",
      apiBaseUrl: state.apiBaseUrl,
      baselineDeploymentId: baseline,
    })
    toast("Deploy started")
  } catch (err) {
    toast(`Deploy failed: ${err.message}`, false)
  } finally {
    btn.disabled = false
    btn.textContent = "Deploy"
    await loadProject()
  }
}

async function runAnalyze() {
  const id = state.projectId
  if (!id) return
  const btn = $("analyzeBtn")
  btn.disabled = true
  const prev = btn.textContent
  btn.textContent = "…"
  try {
    await api(`/api/projects/${id}/analyze`, { method: "POST" })
    toast("Analysis started")
  } catch (err) {
    toast(`Analyze failed: ${err.message}`, false)
  } finally {
    btn.disabled = false
    btn.textContent = prev
    await loadProject()
  }
}

function wire() {
  $("refreshBtn").addEventListener("click", () => void refreshAll())
  $("loginBtn").addEventListener("click", () => {
    chrome.tabs.create({ url: `${state.apiBaseUrl}/auth/github/login` })
  })
  $("openDashBtn").addEventListener("click", () => {
    chrome.tabs.create({ url: `${state.webBaseUrl}/dashboard` })
  })
  $("deployBtn").addEventListener("click", () => void runDeploy())
  $("analyzeBtn").addEventListener("click", () => void runAnalyze())
  $("logsRefreshBtn").addEventListener("click", () => void loadProject())
  $("projectSelect").addEventListener("change", (e) => {
    state.projectId = e.target.value
    void loadProject()
  })
}

async function boot() {
  const s = await settings()
  state.apiBaseUrl = s.apiBaseUrl
  state.webBaseUrl = s.webBaseUrl
  state.projectId = s.projectId
  wire()
  await refreshAll()
  if (state.timer) clearInterval(state.timer)
  state.timer = setInterval(() => void loadProject(), POLL_MS)
}

void boot()
