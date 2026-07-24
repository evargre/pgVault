export function initThemeHelper() {
  function getTheme() {
    const theme = localStorage.getItem("theme");
    return theme === "dark" ? "dark" : "light";
  }

  function setTheme(theme) {
    localStorage.setItem("theme", theme);
    document.documentElement.setAttribute("data-theme", theme);
  }

  window.getTheme = getTheme;
  window.setTheme = setTheme;

  const theme = getTheme();
  setTheme(theme);
}
