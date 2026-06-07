const DEFAULT_API = "http://localhost:8081"
const DEFAULT_WEB = "http://localhost:5173"

const apiInput = document.getElementById("apiBaseUrl")
const webInput = document.getElementById("webBaseUrl")
const status = document.getElementById("status")

async function load() {
  const data = await chrome.storage.sync.get({
    apiBaseUrl: DEFAULT_API,
    webBaseUrl: DEFAULT_WEB,
  })
  apiInput.value = data.apiBaseUrl || DEFAULT_API
  webInput.value = data.webBaseUrl || DEFAULT_WEB
}

function normalizeUrl(v) {
  return String(v || "").trim().replace(/\/$/, "")
}

document.getElementById("saveBtn").addEventListener("click", async () => {
  const apiBaseUrl = normalizeUrl(apiInput.value)
  const webBaseUrl = normalizeUrl(webInput.value)

  if (!/^https?:\/\//i.test(apiBaseUrl) || !/^https?:\/\//i.test(webBaseUrl)) {
    status.style.color = "var(--danger)"
    status.textContent = "Enter valid http(s) URLs"
    return
  }

  await chrome.storage.sync.set({ apiBaseUrl, webBaseUrl })
  status.style.color = "var(--success)"
  status.textContent = "Saved"
})

void load()
