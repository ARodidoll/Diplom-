/** Sync Deploify web app theme → extension storage */
(function () {
  const KEY = "deploify-theme"

  function readTheme() {
    try {
      const saved = localStorage.getItem(KEY)
      if (saved === "light" || saved === "dark") return saved
    } catch {
      /* ignore */
    }
    return document.documentElement.classList.contains("light") ? "light" : "dark"
  }

  function push() {
    const theme = readTheme()
    chrome.storage.sync.set({ theme })
    chrome.storage.local.set({ theme })
  }

  push()

  const obs = new MutationObserver(push)
  obs.observe(document.documentElement, { attributes: true, attributeFilter: ["class"] })

  window.addEventListener("storage", (e) => {
    if (e.key === KEY) push()
  })
})()
