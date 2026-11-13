const themeSelector = document.querySelector("#_settings-theme #theme-select")
if (themeSelector) {
    console.log("theme selector found")
    themeSelector.value = document.documentElement.dataset.theme
    themeSelector.addEventListener("change", () => {
        document.documentElement.dataset.theme = themeSelector.value
        localStorage.setItem("theme", themeSelector.value)
    })
}
