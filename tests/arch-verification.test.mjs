import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import path from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const REPO_ROOT = path.resolve(__dirname, "..");

const SIBLING_AGENTI_BRAND = "/Users/veroled/veroled-agenti/brand";

const EXPECTED_SHA256 = {
  verodeskLogoWhite: "90af2b30742fd8f459fa23841700e5eb6b4892bff1cbd1efdfea6dce2bca5589",
  veroledWordmarkWhite: "97fc9520199ce34d905faf240a78e6d482531fefb62b6034a9d3e831ccce5d4f",
  verodeskFavicon: "cb3021ce563acd9c07b61cb43127261be5d2b3c6bc0a32f7953fc739235ca34c",
};

function sha256File(absPath) {
  return createHash("sha256").update(readFileSync(absPath)).digest("hex");
}

function collectAppFiles(dir, out = []) {
  for (const name of readdirSync(dir)) {
    if (name === ".git" || name === "node_modules" || name === "docs" || name === "tests") {
      continue;
    }
    const full = path.join(dir, name);
    const st = statSync(full);
    if (st.isDirectory()) {
      collectAppFiles(full, out);
    } else if (/\.(html|js|mjs|ts|css|json|svg|go|sql|toml)$/i.test(name)) {
      out.push(full);
    }
  }
  return out;
}

test("report docs/verifica-architetturale.md e DECISIONI.md documentano tutte le scelte architetturali", () => {
  const reportPath = path.join(REPO_ROOT, "docs", "verifica-architetturale.md");
  assert.ok(existsSync(reportPath), "docs/verifica-architetturale.md mancante");
  const report = readFileSync(reportPath, "utf8");

  assert.match(report, /get_contextual_lessons/);
  assert.match(report, /VC7\s*·\s*VEROLED Core/);
  assert.match(report, /VeroHUB/);
  assert.match(report, /EUTM 014713523/);
  assert.match(report, /verodesk-logo-white\.svg/);
  assert.match(report, /0 0 970 133\.42/);
  assert.match(report, /stroke-width="6\.55"/);
  assert.match(report, /apps\/telemetry/);
  assert.match(report, /telemetry\.veroled\.com/);
  assert.match(report, /295f3256-19ea-4944-9dc2-fcf8ab1f9b1a/);
  assert.doesNotMatch(report, /\b(TODO|TBD|FIXME)\b/);

  const decisioni = readFileSync(path.join(REPO_ROOT, "DECISIONI.md"), "utf8");
  assert.match(decisioni, /apps\/telemetry\//);
  assert.match(decisioni, /VC7\s*·\s*VEROLED Core/);
  assert.match(decisioni, /VeroHUB/);
  assert.match(decisioni, /verodesk-logo-white\.svg/);
});

test("zero termini vietati (EUTM 014713523) e zero vecchie sedi dismesse nei sorgenti di verodesk", () => {
  const forbiddenNamingRe = /\b(Hub\s+ONE|VEROLED\s+One|One\s+Lite)\b/i;
  const oldAddressRe = /Via\s+Galileo\s+Ferraris|Isola\s+5[,\s]+Lotto\s+554/i;
  const namingHits = [];
  const addressHits = [];

  for (const file of collectAppFiles(REPO_ROOT)) {
    const text = readFileSync(file, "utf8");
    const rel = path.relative(REPO_ROOT, file);
    if (forbiddenNamingRe.test(text)) namingHits.push(rel);
    if (oldAddressRe.test(text)) addressHits.push(rel);
  }

  assert.deepEqual(namingHits, [], `Termini vietati EUTM 014713523 trovati in: ${namingHits.join(", ")}`);
  assert.deepEqual(addressHits, [], `Vecchi indirizzi trovati in: ${addressHits.join(", ")}`);
});

test("geometria certificata logo VERODESK (V,E,R,O,D,E,K identiche + S spessore 6.55) e integrità brand SVG", () => {
  const verodeskSvgPath = path.join(REPO_ROOT, "apps", "web-viewer", "assets", "verodesk-logo-white.svg");
  const veroledSvgPath = path.join(REPO_ROOT, "apps", "web-viewer", "assets", "logo-veroled-white.svg");
  const faviconSvgPath = path.join(REPO_ROOT, "apps", "web-viewer", "favicon.svg");

  assert.equal(sha256File(verodeskSvgPath), EXPECTED_SHA256.verodeskLogoWhite);
  assert.equal(sha256File(veroledSvgPath), EXPECTED_SHA256.veroledWordmarkWhite);
  assert.equal(sha256File(faviconSvgPath), EXPECTED_SHA256.verodeskFavicon);
  // Icona dell'app: simbolo e colore di VeroDesk con la V certificata in basso (v-mark-mono.svg).
  const favicon = readFileSync(faviconSvgPath, "utf8");
  for (const punti of ["0 1.12 35.37 93.56 42.67 74.48 15.16 1.12 0 1.12", "97.5 1.12 49.03 129.31 50.15 132.11 62.5 132.11 112.47 1.12 97.5 1.12"]) {
    assert.ok(favicon.includes(`points="${punti}"`), "V certificata mancante nella favicon");
  }

  const svg = readFileSync(verodeskSvgPath, "utf8");
  assert.match(svg, /viewBox="0 0 970 133\.42"/);
  assert.match(svg, /aria-label="VERODESK"/);

  // VERO certificato (coordinate identiche a VEROLED / VEROTEK / VEROCRM)
  const expectedVeroPrimitives = [
    'points="0 1.12 35.37 93.56 42.67 74.48 15.16 1.12 0 1.12"',
    'points="97.5 1.12 49.03 129.31 50.15 132.11 62.5 132.11 112.47 1.12 97.5 1.12"',
    'points="131.18 125.56 131.18 132.11 137.54 132.11 218.19 132.11 218.19 125.56 137.54 125.56 137.54 69.8 211.27 69.8 211.27 63.44 137.54 63.44 137.54 7.67 217.07 7.67 217.07 1.12 137.54 1.12 131.18 1.12 131.18 7.67 131.18 63.44 131.18 69.8 131.18 125.56"',
    'd="M341.14,132.11l-30.13-53.33c16.47-5.05,27.51-18.9,27.51-37.61,0-24.14-18.9-40.05-42.85-40.05h-46.78v6.55h46.78c20.4,0,35.93,12.54,35.93,33.5s-16.09,33.5-35.93,33.5h-46.78v57.45h6.36v-50.9h40.42c2.99,0,5.99-.38,8.8-.75l29.19,51.65h7.49Z"',
    'd="M427.03,0c-36.49,0-63.44,29.94-63.44,66.8s26.95,66.62,63.44,66.62,63.62-29.94,63.62-66.62S463.71,0,427.03,0M427.03,127.06c-32.94,0-56.33-27.13-56.33-60.26s23.39-60.26,56.33-60.26,56.51,26.95,56.51,60.26-23.39,60.26-56.51,60.26"',
  ];
  for (const snippet of expectedVeroPrimitives) {
    assert.ok(svg.includes(snippet), `Geometria VERO mancante o alterata: ${snippet.slice(0, 48)}`);
  }

  // D identica a VEROLED
  const expectedDPath =
    "M773.03 1.12h-36.49v6.36h36.49c34.99 0 61.19 21.15 61.19 59.13s-26.95 58.95-61.19 58.95h-29.94V74.1h-6.55v58.01h36.49c39.48 0 68.86-23.39 68.86-65.49s-29.56-65.5-68.86-65.5";
  assert.ok(svg.includes(`d="${expectedDPath}"`), "Geometria D di VEROLED non trovata");

  // E stencil 3 barre identica a VEROTEK
  const expectedERects = [
    '<rect x="626.00" y="1.12" width="85.89" height="6.55"/>',
    '<rect x="626.00" y="63.44" width="80.09" height="6.36"/>',
    '<rect x="626.00" y="125.56" width="87.02" height="6.55"/>',
  ];
  for (const rect of expectedERects) {
    assert.ok(svg.includes(rect), `Barra E stencil mancante: ${rect}`);
  }

  // S con spessore 6.55
  assert.match(svg, /stroke-width="6\.55"/);

  // K identica a VEROTEK
  const expectedKParts = [
    '<rect x="738.00" y="1.12" width="6.55" height="130.99"/>',
    'points="815.50 1.12 824.76 1.12 755.50 70.38 755.50 61.12"',
    'points="771.20 54.70 776.10 49.80 826.04 132.11 818.20 132.11"',
  ];
  for (const kPart of expectedKParts) {
    assert.ok(svg.includes(kPart), `Geometria K di VEROTEK mancante: ${kPart}`);
  }

  // Cross-check opzionale verso sorgenti centrali veroled-agenti se presenti sul disco locale
  const verotekMaster = path.join(SIBLING_AGENTI_BRAND, "verotek", "verotek-logo-white.svg");
  const verocrmMaster = path.join(SIBLING_AGENTI_BRAND, "verocrm", "verocrm-logo-white.svg");
  const veroledMaster = path.join(SIBLING_AGENTI_BRAND, "veroled", "wordmark-white.svg");
  if (existsSync(verotekMaster) && existsSync(verocrmMaster) && existsSync(veroledMaster)) {
    const verotekSvg = readFileSync(verotekMaster, "utf8");
    const verocrmSvg = readFileSync(verocrmMaster, "utf8");
    const veroledSvg = readFileSync(veroledMaster, "utf8");
    for (const snippet of expectedVeroPrimitives) {
      assert.ok(verotekSvg.includes(snippet), "VERO deve coincidere con verotek-logo-white.svg");
      assert.ok(verocrmSvg.includes(snippet), "VERO deve coincidere con verocrm-logo-white.svg");
    }
    assert.ok(veroledSvg.includes(expectedDPath), "D deve coincidere con wordmark-white.svg");
    for (const rect of expectedERects) {
      assert.ok(verotekSvg.includes(rect), "E deve coincidere con verotek-logo-white.svg");
    }
    for (const kPart of expectedKParts) {
      assert.ok(verotekSvg.includes(kPart), "K deve coincidere con verotek-logo-white.svg");
    }
  }
});

test("campagna sponsor VC7 · VEROLED Core e integrazione telemetria in web-viewer e signaling", () => {
  const campaigns = JSON.parse(
    readFileSync(path.join(REPO_ROOT, "apps", "web-viewer", "campaigns.json"), "utf8")
  );
  assert.equal(campaigns.campaigns.length >= 1, true);
  const vc7 = campaigns.campaigns.find((c) => c.id === "vc7-core");
  assert.ok(vc7, "Campagna vc7-core mancante");
  assert.equal(vc7.brand, "VEROLED");
  assert.equal(vc7.brandLogo, "/assets/logo-veroled-white.svg");
  assert.match(vc7.ctaUrl, /^https:\/\/veroled\.com\/hardware\/vc7\//);
  assert.match(vc7.summarySubline, /VC7\s*·\s*VEROLED Core/);
  assert.ok(Array.isArray(vc7.slides) && vc7.slides.length >= 4);

  const html = readFileSync(path.join(REPO_ROOT, "apps", "web-viewer", "index.html"), "utf8");
  assert.match(html, /src="\/assets\/verodesk-logo-white\.svg"/);
  assert.match(html, /src="https:\/\/telemetry\.veroled\.com\/t\.js"/);
  assert.match(html, /VC7\s*·\s*VEROLED Core/);

  const signalingSrc = readFileSync(path.join(REPO_ROOT, "apps", "signaling", "src", "index.ts"), "utf8");
  assert.match(signalingSrc, /https:\/\/telemetry\.veroled\.com\/t/);
});

test("Worker telemetria unica confermato in apps/telemetry con binding D1 e migrazione SQL", () => {
  const wrangler = readFileSync(path.join(REPO_ROOT, "apps", "telemetry", "wrangler.toml"), "utf8");
  assert.match(wrangler, /name\s*=\s*"veroled-telemetry"/);
  assert.match(wrangler, /telemetry\.veroled\.com/);
  assert.match(wrangler, /database_name\s*=\s*"veroled-telemetry-db"/);
  assert.match(wrangler, /database_id\s*=\s*"295f3256-19ea-4944-9dc2-fcf8ab1f9b1a"/);

  const migration = readFileSync(
    path.join(REPO_ROOT, "apps", "telemetry", "migrations", "0001_telemetry.sql"),
    "utf8"
  );
  assert.match(migration, /CREATE TABLE IF NOT EXISTS events/);
  assert.match(migration, /idx_events_tool_event/);
});

test("SEO, Open Graph, robots.txt, sitemap.xml, llms.txt, landing /alternativa-anydesk/ e packager DMG macOS", () => {
  const webRoot = path.join(REPO_ROOT, "apps", "web-viewer");
  const indexHtml = readFileSync(path.join(webRoot, "index.html"), "utf8");
  assert.match(indexHtml, /<meta name="description" content="[^"]{60,}"/);
  assert.match(indexHtml, /<link rel="canonical" href="https:\/\/desk\.verotek\.io\/"/);
  assert.match(indexHtml, /property="og:image" content="https:\/\/desk\.verotek\.io\/assets\/og-verodesk\.png"/);
  assert.match(indexHtml, /"@type":\s*"SoftwareApplication"/);
  assert.match(indexHtml, /href="\/alternativa-anydesk\/"/);

  const ogPng = readFileSync(path.join(webRoot, "assets", "og-verodesk.png"));
  // Firma PNG + dimensioni IHDR 1200x630
  assert.equal(ogPng.subarray(0, 8).toString("hex"), "89504e470d0a1a0a");
  assert.equal(ogPng.readUInt32BE(16), 1200);
  assert.equal(ogPng.readUInt32BE(20), 630);

  const robots = readFileSync(path.join(webRoot, "robots.txt"), "utf8");
  assert.match(robots, /Sitemap:\s*https:\/\/desk\.verotek\.io\/sitemap\.xml/);
  assert.match(robots, /Disallow:\s*\/api\//);

  const sitemap = readFileSync(path.join(webRoot, "sitemap.xml"), "utf8");
  assert.match(sitemap, /https:\/\/desk\.verotek\.io\//);
  assert.match(sitemap, /https:\/\/desk\.verotek\.io\/alternativa-anydesk\//);

  const llms = readFileSync(path.join(webRoot, "llms.txt"), "utf8");
  assert.match(llms, /desk\.verotek\.io/);
  assert.match(llms, /VC7 · VEROLED Core/);
  assert.match(llms, /https:\/\/apps\.apple\.com\/it\/app\/verodesk\/id6846819014/);

  assert.match(indexHtml, /<meta name="apple-itunes-app" content="app-id=6846819014"/);
  assert.match(indexHtml, /https:\/\/apps\.apple\.com\/it\/app\/verodesk\/id6846819014/);

  const altHtml = readFileSync(path.join(webRoot, "alternativa-anydesk", "index.html"), "utf8");
  assert.match(altHtml, /<link rel="canonical" href="https:\/\/desk\.verotek\.io\/alternativa-anydesk\/"/);
  assert.match(altHtml, /src="\/assets\/verodesk-logo-white\.svg"/);
  assert.match(altHtml, /"@type":\s*"FAQPage"/);
  assert.match(altHtml, /src="https:\/\/telemetry\.veroled\.com\/t\.js"/);
  assert.match(altHtml, /<meta name="apple-itunes-app" content="app-id=6846819014"/);
  assert.match(altHtml, /https:\/\/apps\.apple\.com\/it\/app\/verodesk\/id6846819014/);

  const dmgScript = path.join(REPO_ROOT, "scripts", "build-dmg-mac.sh");
  assert.ok(existsSync(dmgScript), "scripts/build-dmg-mac.sh mancante");
  const dmgContent = readFileSync(dmgScript, "utf8");
  assert.match(dmgContent, /hdiutil create/);
  assert.match(dmgContent, /notarytool submit/);
});
