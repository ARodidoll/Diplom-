const DEFAULT_API = "http://localhost:8081"
const DEFAULT_WEB = "http://localhost:5173"

async function load() {
  const sync = await chrome.storage.sync.get({
    apiBaseUrl: DEFAULT_API,
    webBaseUrl: DEFAULT_WEB,
  })
  const apiBase = String(sync.apiBaseUrl || DEFAULT_API).replace(/\/$/, "")
  const webBase = String(sync.webBaseUrl || DEFAULT_WEB).replace(/\/$/, "")

  const statusLine = document.getElementById("statusLine")
  const loginBtn = document.getElementById("loginBtn")

  try {
    const res = await fetch(`${apiBase}/api/me`, {
      credentials: "include",
      headers: { "Content-Type": "application/json" },
    })
    if (res.ok) {
      const me = await res.json()
      statusLine.textContent = me.username || me.email || "Signed in"
      loginBtn.classList.add("hidden")
    } else {
      statusLine.textContent = "Not signed in"
      loginBtn.classList.remove("hidden")
    }
  } catch {
    statusLine.textContent = "Backend offline"
    loginBtn.classList.remove("hidden")
  }

  document.getElementById("openPanelBtn").onclick = async () => {
    const [tab] = await chrome.tabs.query({ active: true, currentWindow: true })
    if (tab?.windowId) await chrome.sidePanel.open({ windowId: tab.windowId })
    window.close()
  }

  document.getElementById("openDashBtn").onclick = () => {
    chrome.tabs.create({ url: `${webBase}/dashboard` })
    window.close()
  }

  loginBtn.onclick = () => {
    chrome.tabs.create({ url: `${apiBase}/auth/github/login` })
    window.close()
  }

  document.getElementById("settingsBtn").onclick = () => chrome.runtime.openOptionsPage()
}

void load()
