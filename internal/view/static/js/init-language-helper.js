import { en } from "./locales/en.js";
import { cat, catPatterns } from "./locales/cat.js";
import { es } from "./locales/es.js";
import { fr } from "./locales/fr.js";
import { it } from "./locales/it.js";
import { zh } from "./locales/zh.js";
import { ru } from "./locales/ru.js";
import { pt } from "./locales/pt.js";
import { generatedLocales, localeKeys } from "./locales/generated-locales.js";
import { localePatterns } from "./locales/locale-patterns.js";

export function initLanguageHelper() {
  const english = Object.fromEntries(localeKeys.map((key) => [key, key]));
  const languages = {
    en: { ...english, ...en }, ca: { ...generatedLocales.ca, ...cat },
    es: { ...generatedLocales.es, ...es }, fr: { ...generatedLocales.fr, ...fr },
    it: { ...generatedLocales.it, ...it }, zh: { ...generatedLocales.zh, ...zh },
    ru: { ...generatedLocales.ru, ...ru }, pt: { ...generatedLocales.pt, ...pt },
  };
  const supportedLanguages = Object.keys(languages);
  const textState = new WeakMap();
  const attributeState = new WeakMap();
  let applying = false;

  function getLanguage() {
    const stored = localStorage.getItem("language");
    return supportedLanguages.includes(stored) ? stored : "en";
  }

  function translate(source, language) {
    const normalized = source.replace(/\s+/g, " ").trim();
    const exact = languages[language][source] || languages[language][normalized];
    if (exact) return exact;
    const patterns = language === "ca" ? catPatterns : (localePatterns[language] || []);
    for (const [pattern, replacement] of patterns) {
      if (pattern.test(normalized)) return normalized.replace(pattern, replacement);
    }
    return source;
  }

  function translateTextNode(node, language) {
    if (!node.parentElement || node.parentElement.closest("script, style, textarea, [data-no-i18n]")) return;
    const match = node.nodeValue.match(/^(\s*)(.*?)(\s*)$/s);
    if (!match || !match[2]) return;

    let state = textState.get(node);
    if (!state || node.nodeValue !== state.rendered) {
      state = { source: match[2], prefix: match[1], suffix: match[3], rendered: node.nodeValue };
    }
    const rendered = state.prefix + translate(state.source, language) + state.suffix;
    state.rendered = rendered;
    textState.set(node, state);
    if (node.nodeValue !== rendered) node.nodeValue = rendered;
  }

  function translateAttributes(element, language) {
    for (const name of ["placeholder", "title", "aria-label"]) {
      if (!element.hasAttribute(name)) continue;
      let states = attributeState.get(element) || {};
      let state = states[name];
      const current = element.getAttribute(name);
      if (!state || current !== state.rendered) state = { source: current, rendered: current };
      const rendered = translate(state.source, language);
      state.rendered = rendered;
      states[name] = state;
      attributeState.set(element, states);
      if (current !== rendered) element.setAttribute(name, rendered);
    }
  }

  function applyLanguage(root = document) {
    if (applying) return;
    applying = true;
    const language = getLanguage();
    document.documentElement.lang = language;
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) translateTextNode(walker.currentNode, language);
    const elements = root.querySelectorAll ? root.querySelectorAll("[placeholder], [title], [aria-label]") : [];
    elements.forEach((element) => translateAttributes(element, language));
    applying = false;
  }

  function setLanguage(language) {
    localStorage.setItem("language", supportedLanguages.includes(language) ? language : "en");
    applyLanguage();
    window.dispatchEvent(new CustomEvent("language:changed", { detail: getLanguage() }));
  }

  window.getLanguage = getLanguage;
  window.setLanguage = setLanguage;
  window.applyLanguage = applyLanguage;

  const observer = new MutationObserver((mutations) => {
    if (applying) return;
    for (const mutation of mutations) {
      if (mutation.type === "characterData") translateTextNode(mutation.target, getLanguage());
      mutation.addedNodes.forEach((node) => {
        if (node.nodeType === Node.TEXT_NODE) translateTextNode(node, getLanguage());
        if (node.nodeType === Node.ELEMENT_NODE) applyLanguage(node);
      });
    }
  });

  const start = () => {
    applyLanguage();
    observer.observe(document.body, { childList: true, subtree: true, characterData: true });
  };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
}
