/** Apply theme from chrome.storage.sync (set by web dashboard) */
(function () {
  function normalize(theme) {
    return theme === "light" ? "light" : "dark"
  }

  function apply(theme) {
    document.documentElement.setAttribute("data-theme", normalize(theme))
  }

  function refreshFromStorage() {
    chrome.storage.sync.get({ theme: null }, (syncData) => {
      const syncTheme = syncData?.theme
      if (syncTheme === "light" || syncTheme === "dark") {
        apply(syncTheme)
        return
      }
      chrome.storage.local.get({ theme: "dark" }, (localData) => apply(localData.theme))
    })
  }

  refreshFromStorage()

  chrome.storage.onChanged.addListener((changes, area) => {
    if ((area === "sync" || area === "local") && changes.theme) {
      apply(changes.theme.newValue)
    }
  })

  window.addEventListener("focus", refreshFromStorage)
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") refreshFromStorage()
  })
})()
