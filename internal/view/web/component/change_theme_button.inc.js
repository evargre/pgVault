window.alpineChangeThemeButton = function () {
  return {
    theme: "light",

    loadTheme() {
      const theme = window.getTheme();
      this.theme = theme;
    },

    setTheme(theme) {
      window.setTheme(theme);
      this.theme = theme;
    },

    init() {
      this.loadTheme();
    },
  };
};
