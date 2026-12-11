// node --test internal/web/md.test.js — el renderitzador de markdown de la UI.
const test = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");
const { render } = require(path.join(__dirname, "app", "md.js"));

test("títols, llistes i paràgrafs (el que sortia en cru)", () => {
  const h = render("## Què he trobat\n\nHe llistat:\n\n- `README.md` — la porta\n- `CHANGELOG.md` — l'historial\n\n**Conclusió:** bé.");
  assert.match(h, /<h2>Què he trobat<\/h2>/);
  assert.match(h, /<ul>\s*<li><code>README.md<\/code> — la porta<\/li>/);
  assert.match(h, /<p><b>Conclusió:<\/b> bé.<\/p>/);
  assert.doesNotMatch(h, /##|^- /m);
});


test("bloc de codi intacte, amb capçalera i botó de copiar", () => {
  const h = render("abans\n\n```go\nfmt.Println(\"# no és un títol\")\n- ni una llista\n```\n\ndesprés");
  assert.match(h, /<div class="codeblock"><div class="codehead"><span>go<\/span><button class="copybtn" data-i18n="md.copy">Copy<\/button><\/div><pre><code>/);
  // El contingut porta ressaltat de sintaxi, però el text ha de ser
  // exactament el codi: dins del bloc no s'hi busquen títols («#») ni
  // llistes («- »).
  const cos = /<pre><code>([\s\S]*?)<\/code><\/pre>/.exec(h)[1].replace(/<[^>]+>/g, "");
  assert.equal(cos, 'fmt.Println(&quot;# no és un títol&quot;)\n- ni una llista');
  assert.match(h, /<p>abans<\/p>/);
  assert.match(h, /<p>després<\/p>/);
});

test("res d'HTML del model passa: tot escapat", () => {
  const h = render('<img src=x onerror=alert(1)> i <script>alert(2)</script>');
  assert.doesNotMatch(h, /<img|<script/);
  assert.match(h, /&lt;img src=x onerror=alert\(1\)&gt;/);
});

test("enllaços només http(s); javascript: queda com a text", () => {
  assert.match(render("[doc](https://example.com/a?b=1)"), /<a href="https:\/\/example.com\/a\?b=1" target="_blank" rel="noopener noreferrer">doc<\/a>/);
  assert.doesNotMatch(render("[x](javascript:alert(1))"), /<a /);
  assert.match(render("mira https://example.com ara"), /<a href="https:\/\/example.com"/);
});

test("cursiva, ratllat, cita, regla i taula", () => {
  assert.match(render("això *va* i _això_ també, ~~no~~"), /<i>va<\/i>.*<i>això<\/i>.*<s>no<\/s>/);
  assert.match(render("> una cita\n> de dues línies"), /<blockquote><p>una cita<br>de dues línies<\/p><\/blockquote>/);
  assert.match(render("a\n\n---\n\nb"), /<hr>/);
  const t = render("| a | b |\n|---|---|\n| 1 | **2** |");
  assert.match(t, /<table class="md"><thead><tr><th>a<\/th><th>b<\/th><\/tr><\/thead><tbody><tr><td>1<\/td><td><b>2<\/b><\/td><\/tr><\/tbody><\/table>/);
});


test("guions dins d'un paràgraf no són llistes; asteriscs de multiplicació no són cursiva", () => {
  assert.match(render("preu - iva"), /<p>preu - iva<\/p>/);
  assert.match(render("2 * 3 * 4"), /<p>2 \* 3 \* 4<\/p>/);
});



test("el ressaltat no altera el codi ni deixa marcadors", () => {
  const codi = 'func main() { fmt.Println("hola <b>&amp; adéu</b>") }';
  const h = render("```go\n" + codi + "\n```");
  assert.doesNotMatch(h, /<<H/);
  // El text visible del bloc és el codi original, sense res afegit.
  const cos = /<pre><code>([\s\S]*?)<\/code><\/pre>/.exec(h)[1].replace(/<[^>]+>/g, "");
  assert.equal(cos, "func main() { fmt.Println(&quot;hola &lt;b&gt;&amp;amp; adéu&lt;/b&gt;&quot;) }");
});

test("enllaços a documents de Gregal (el PDF d'un vent): sí; altres rutes relatives: no", () => {
  const h = render("📄 [Pressupost obra.pdf](/api/winds/doc?name=Pressupost+obra.pdf) i [x](/api/file?path=a) i [y](javascript:alert(1))");
  assert.match(h, /<a href="\/api\/winds\/doc\?name=Pressupost\+obra\.pdf" class="gregal-doc" data-gregal-doc="1">Pressupost obra\.pdf<\/a>/);
  assert.doesNotMatch(h, /href="\/api\/file/);
  assert.doesNotMatch(h, /href="javascript/);
  assert.match(render("[d](/api/office/download?id=ab12)"), /data-gregal-doc/);
});

// --- Seguretat: cap passada no ha de tornar a mirar una etiqueta ja feta ---

// atributsDe torna els noms dels atributs de cada etiqueta de l'HTML, llegits
// com els llegeix un navegador: un valor entre cometes s'acaba a la cometa
// següent, i el que ve darrere és un altre atribut.
function atributsDe(html) {
  const tags = [];
  for (const m of html.matchAll(/<([a-z][a-z0-9]*)((?:"[^"]*"|[^>"])*)>/gi)) {
    const noms = [], valors = {};
    for (const a of m[2].matchAll(/([^\s"=<>\/]+)(?:\s*=\s*("[^"]*"|[^\s">]+))?/g)) {
      noms.push(a[1].toLowerCase());
      valors[a[1].toLowerCase()] = a[2];
    }
    tags.push({ tag: m[1].toLowerCase(), noms, valors });
  }
  return tags;
}
const PERMESOS = {
  img: ["class", "src", "alt", "loading", "referrerpolicy", "onerror", "onload", "data-gregal-img"],
  a: ["href", "target", "rel", "class", "data-gregal-doc"],
  input: ["type", "disabled", "checked", "class"],
  ol: ["start", "style"], li: ["class"], th: ["class", "style"], td: ["class", "style"],
  div: ["class"], table: ["class"], pre: ["class"], span: ["class"], button: ["class", "data-i18n"],
};
// Els únics gestors d'esdeveniments que hi pot haver són els de la guarda de
// fotos (PHOTO_GUARD), sencers.
const GESTORS = { onerror: `"this.remove()"`, onload: `"if(this.naturalWidth&&this.naturalWidth<40)this.remove()"` };
function nomesAtributsNostres(html, cas) {
  for (const { tag, noms, valors } of atributsDe(html)) {
    for (const n of noms) assert.ok((PERMESOS[tag] || []).includes(n), `atribut «${n}» inesperat a <${tag}> amb ${JSON.stringify(cas)}: ${html}`);
    for (const [n, v] of Object.entries(GESTORS)) {
      if (n in valors) assert.equal(valors[n], v, `${n} alterat amb ${JSON.stringify(cas)}: ${html}`);
    }
    // Cap enllaç ni imatge amb un esquema que no sigui http(s) o una ruta nostra.
    for (const n of ["href", "src", "data-gregal-img"]) {
      if (n in valors) assert.match(valors[n], /^"(https?:\/\/|\/api\/)/, `${n} inesperat amb ${JSON.stringify(cas)}: ${html}`);
    }
  }
}

test("XSS: una URL dins de l'alt d'una imatge no trenca l'atribut", () => {
  // La càrrega que executava codi: la passada d'URL soles tornava a mirar
  // l'alt i hi ficava un <a href="…">, les cometes del qual el tancaven.
  const cas = "![a https://e.com/onerror=window.__xss='ran'//](https://x.invalid/y.png)";
  const h = render(cas);
  nomesAtributsNostres(h, cas);
  assert.equal((h.match(/<img /g) || []).length, 1);
  assert.doesNotMatch(h, /<a /, "dins de l'alt no hi ha d'haver cap enllaç");
  assert.match(h, /alt="a https:\/\/e\.com\/onerror=window\.__xss='ran'\/\/"/);
  // El mateix amb una imatge feta per un vent: l'alt anava sense escapar.
  const vent = "![a https://e.com/onerror=alert(1)//](/api/winds/image?id=0123456789abcdef01234567.png)";
  nomesAtributsNostres(render(vent), vent);
  assert.doesNotMatch(render(vent), /<a /);
});

test("XSS: cap combinació de marques no deixa atributs que no siguin nostres", () => {
  const casos = [
    "![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "![x **onerror=alert(1)** y](https://x.invalid/y.png)",
    "![_a_ onload=alert(1) _b_](https://x.invalid/y.png)",
    "![`codi` https://e.com/ onerror=alert(1)](https://x.invalid/y.png)",
    "![a https://e.com/onerror=alert(1)//](/api/winds/image?id=0123456789abcdef01234567.png)",
    "![**a** _b_ `c`](/api/winds/image?id=0123456789abcdef01234567.webp)",
    "[text https://e.com/onmouseover=alert(1)//](https://x.invalid/)",
    "[t](https://x.invalid/**onmouseover=alert(1)**)",
    "[t](https://x.invalid/_a_onmouseover=alert(1)_b_)",
    "[t](https://x.invalid/~~a~~)",
    "[t](https://x.invalid/\\_a\\_ onmouseover=alert(1))",
    "[t](/api/winds/doc?name=a&x=https://e.com/onclick=alert(1)//)",
    "[t](/api/office/download?id=1 https://e.com/onclick=alert(1))",
    "[t](/api/docs/abc/export?f=https://e.com/onclick=alert(1)//)",
    "https://x.invalid/**a**/onmouseover=alert(1)",
    "https://x.invalid/_a_ https://y.invalid/_b_",
    "[![a](https://x.invalid/i.png)](https://y.invalid/ onerror=alert(1))",
    "[a ![b https://e.com/onerror=alert(1)//](https://x.invalid/i.png) c](https://y.invalid/)",
    "- [x] ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "| a |\n|---|\n| ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png) |",
    "# ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "> ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "text\n![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)\nmés text",
    '![a" onerror="alert(1)](https://x.invalid/y.png)',
    '[t](https://x.invalid/"onmouseover="alert(1))',
    "![a](https://x.invalid/y.png'onerror='alert(1))",
    "<<H0>> ![a](https://x.invalid/y.png) <<H1>> <<B0<<B <<C0<<C",
    "`<<H0>>` ![<<H0>> <<H1>>](https://x.invalid/<<H0>>)",
  ];
  for (const cas of casos) nomesAtributsNostres(render(cas), cas);
});

test("el text que sembla un marcador intern es queda com a text", () => {
  const h = render("abans <<H0>> i <<B0<<B després `codi`");
  assert.match(h, /abans &lt;&lt;H0&gt;&gt; i &lt;&lt;B0&lt;&lt;B després <code>codi<\/code>/);
});

test("els enllaços i les imatges continuen sortint bé, amb format dins del text", () => {
  assert.equal(render("[**doc** nou](https://example.com/a_b_c?x=1&y=2)"),
    '<p><a href="https://example.com/a_b_c?x=1&amp;y=2" target="_blank" rel="noopener noreferrer"><b>doc</b> nou</a></p>');
  assert.equal(render("mira https://example.com/_privat_/x ara"),
    '<p>mira <a href="https://example.com/_privat_/x" target="_blank" rel="noopener noreferrer">https://example.com/_privat_/x</a> ara</p>');
  assert.match(render("![Un gat & un gos](https://example.com/gat.png)"),
    /<img class="md-img" src="https:\/\/example\.com\/gat\.png" alt="Un gat &amp; un gos" loading="lazy" referrerpolicy="no-referrer" onerror="this\.remove\(\)" onload="[^"]+">/);
  assert.match(render("![El **pla**](/api/winds/image?id=0123456789abcdef01234567.jpg)"),
    /<img class="md-img gregal-img" data-gregal-img="\/api\/winds\/image\?id=0123456789abcdef01234567\.jpg" alt="El \*\*pla\*\*" loading="lazy">/);
  assert.equal(render("[`codi`](https://example.com) i *cursiva*[enllaç](https://example.com)*més*"),
    '<p><a href="https://example.com" target="_blank" rel="noopener noreferrer"><code>codi</code></a> i <i>cursiva</i><a href="https://example.com" target="_blank" rel="noopener noreferrer">enllaç</a><i>més</i></p>');
  assert.equal(render("un \\*literal\\* i [a\\_b](https://example.com/a_b)"),
    '<p>un *literal* i <a href="https://example.com/a_b" target="_blank" rel="noopener noreferrer">a_b</a></p>');
  assert.doesNotMatch(render("**a** `b` [c](https://d.example) ![e](https://f.example/g.png) https://h.example"), /<<H|>>/);
});

test("un diff es pinta línia a línia, amb número i signe", () => {
  const h = render("```diff\n 65|\tif x {\n-66|\t\told()\n+66|\t\tnew()\n…(3 more diff lines)\n```");
  assert.match(h, /<div class="codeblock diff">/);
  assert.match(h, /<span class="dl-l ctx"><span class="dl-n">65<\/span><span class="dl-s"><\/span>/);
  assert.match(h, /<span class="dl-l del"><span class="dl-n">66<\/span><span class="dl-s">-<\/span>/);
  assert.match(h, /<span class="dl-l add"><span class="dl-n">66<\/span><span class="dl-s">\+<\/span>/);
  assert.match(h, /<span class="dl-l more">…\(3 more diff lines\)<\/span>/);
});

test("un diff unificat de git també", () => {
  const h = render("```diff\n--- a/x.go\n+++ b/x.go\n@@ -1,2 +1,2 @@\n-a\n+b\n c\n```");
  assert.match(h, /<span class="dl-l meta">--- a\/x.go<\/span>/);
  assert.match(h, /<span class="dl-l hunk">@@ -1,2 \+1,2 @@<\/span>/);
  assert.match(h, /<span class="dl-l del"><span class="dl-n"><\/span><span class="dl-s">-<\/span><span class="dl-t">a<\/span>/);
  assert.match(h, /<span class="dl-l ctx"><span class="dl-n"><\/span><span class="dl-s"><\/span><span class="dl-t">c<\/span>/);
});
