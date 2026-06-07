chrome.runtime.onInstalled.addListener(() => {
  chrome.sidePanel.setPanelBehavior({ openPanelOnActionClick: false }).catch(() => undefined)
})

const WATCHERS_KEY = "deployWatchers"
const WATCH_ALARM = "deployWatchAlarm"
const TERMINAL_STATUSES = new Set(["healthy", "failed", "rolled_back"])

async function getWatchers() {
  const data = await chrome.storage.local.get({ [WATCHERS_KEY]: [] })
  return Array.isArray(data[WATCHERS_KEY]) ? data[WATCHERS_KEY] : []
}

async function saveWatchers(items) {
  await chrome.storage.local.set({ [WATCHERS_KEY]: items })
}

function buildDeployMessage(item, deployment) {
  const status = String(deployment?.status || "unknown")
  const health = String(deployment?.health_status || "")
  const label = health ? `${status} / ${health}` : status
  return `${item.projectName}: deploy finished with ${label}`
}

async function showNotification(title, message) {
  try {
    await chrome.notifications.create({
      type: "basic",
      iconUrl: "icon-128.png",
      title,
      message,
      priority: 2,
    })
  } catch {
    // Best effort notification.
  }
}

async function pollProject(item) {
  try {
    const resp = await fetch(`${item.apiBaseUrl}/api/projects/${item.projectId}/deployments`, {
      method: "GET",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
    })
    if (!resp.ok) {
      return { keep: true, item }
    }

    const list = await resp.json()
    if (!Array.isArray(list) || list.length === 0) {
      return { keep: true, item }
    }

    const latest = list[0]
    const latestId = String(latest.id || "")
    const latestStatus = String(latest.status || "")
    const hasNewDeployment = latestId && latestId !== String(item.baselineDeploymentId || "")
    const isTerminal = TERMINAL_STATUSES.has(latestStatus)

    if (hasNewDeployment && !item.activeDeploymentId) {
      item.activeDeploymentId = latestId
    }

    if (item.activeDeploymentId && latestId === item.activeDeploymentId && isTerminal) {
      await showNotification("Deploify", buildDeployMessage(item, latest))
      return { keep: false, item }
    }

    if (hasNewDeployment && isTerminal) {
      await showNotification("Deploify", buildDeployMessage(item, latest))
      return { keep: false, item }
    }

    const timeoutMs = 30 * 60 * 1000
    if (Date.now() - Number(item.startedAt || Date.now()) > timeoutMs) {
      await showNotification("Deploify", `${item.projectName}: deploy watcher timed out`) 
      return { keep: false, item }
    }

    return { keep: true, item }
  } catch {
    return { keep: true, item }
  }
}

async function runWatchCycle() {
  const watchers = await getWatchers()
  if (!watchers.length) {
    await chrome.alarms.clear(WATCH_ALARM)
    return
  }

  const next = []
  for (const item of watchers) {
    const result = await pollProject(item)
    if (result.keep) {
      next.push(result.item)
    }
  }
  await saveWatchers(next)

  if (!next.length) {
    await chrome.alarms.clear(WATCH_ALARM)
  }
}

chrome.runtime.onMessage.addListener((message, _sender, sendResponse) => {
  if (message?.type !== "watchDeployCompletion") return

  const incoming = {
    projectId: String(message.projectId || ""),
    projectName: String(message.projectName || "Project"),
    apiBaseUrl: String(message.apiBaseUrl || "").replace(/\/$/, ""),
    baselineDeploymentId: String(message.baselineDeploymentId || ""),
    startedAt: Date.now(),
    activeDeploymentId: "",
  }

  if (!incoming.projectId || !incoming.apiBaseUrl) {
    sendResponse({ ok: false })
    return
  }

  ;(async () => {
    const items = await getWatchers()
    const filtered = items.filter((x) => String(x.projectId) !== incoming.projectId)
    filtered.push(incoming)
    await saveWatchers(filtered)
    await chrome.alarms.create(WATCH_ALARM, { periodInMinutes: 0.2 })
    sendResponse({ ok: true })
  })().catch(() => sendResponse({ ok: false }))

  return true
})

chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name !== WATCH_ALARM) return
  void runWatchCycle()
})
