import fs from "fs";
import { execSync } from "child_process";

const keysContent = fs.readFileSync(
  "/opt/backups/pgvault-src/internal/view/static/js/locales/generated-locales.js",
  "utf8",
);
const keyMatch = keysContent.match(/export const localeKeys = \[([\s\S]*?)\];/);
const localeKeys = new Set(
  JSON.parse(
    "[" +
      keyMatch[1]
        .split("\n")
        .filter((l) => l.trim().startsWith('"'))
        .map((l) => l.trim().replace(/,$/, ""))
        .join(",") +
      "]",
  ),
);

const patterns = [
  /SpanText\("([^"]+)"\)/g,
  /H1Text\("([^"]+)"\)/g,
  /H2Text\("([^"]+)"\)/g,
  /H3Text\("([^"]+)"\)/g,
  /H4Text\("([^"]+)"\)/g,
  /PText\("([^"]+)"\)/g,
  /Label:\s*"([^"]+)"/g,
  /Title:\s*"([^"]+)"/g,
  /Subtitle:\s*"([^"]+)"/g,
  /HelpText:\s*"([^"]+)"/g,
  /ModalTitle:\s*"([^"]+)"/g,
  /SectionTab\{Label:\s*"([^"]+)"/g,
  /nodx\.Text\("([^"]+)"\)/g,
  /Data\("tip",\s*"([^"]+)"\)/g,
  /booleanToggle\("[^"]+",\s*"([^"]+)"/g,
];

const files = execSync('find /opt/backups/pgvault-src/internal/view/web -name "*.go"')
  .toString()
  .trim()
  .split("\n");

const found = new Set();
for (const file of files) {
  const content = fs.readFileSync(file, "utf8");
  for (const p of patterns) {
    let m;
    p.lastIndex = 0;
    while ((m = p.exec(content))) {
      const s = m[1].replace(/\s+/g, " ").trim();
      if (
        s.length > 1 &&
        !s.includes("${") &&
        !/^[\/\\]/.test(s) &&
        !s.startsWith("http") &&
        !/^[0-9]+ days$/.test(s) &&
        !/^(My |john@|admin@|backups@|smtp\.|postgresql:|s3-|us-west|production|587|30|123456|foo|bar|\*\*)/.test(s)
      ) {
        found.add(s);
      }
    }
  }
}

const missing = [...found].filter((k) => !localeKeys.has(k)).sort();
console.log("Missing count:", missing.length);
for (const k of missing) console.log("-", JSON.stringify(k));
