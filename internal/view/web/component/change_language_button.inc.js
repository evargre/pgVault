window.alpineChangeLanguageButton = function () {
  return {
    language: "en",
    init() {
      this.language = window.getLanguage();
      window.addEventListener("language:changed", (event) => this.language = event.detail);
    },
    setLanguage(language) {
      window.setLanguage(language);
      this.language = language;
    },
  };
};
