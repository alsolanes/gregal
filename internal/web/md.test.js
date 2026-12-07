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

test("llistes numerades i nivells per sagnat", () => {
  const h = render("1. un\n2. dos\n   - sub a\n   - sub b\n3. tres");
  assert.match(h, /<ol>\s*<li>un<\/li>\s*<li>dos<\/li>\s*<ul>\s*<li>sub a<\/li>\s*<li>sub b<\/li>\s*<\/ul>\s*<li>tres<\/li>\s*<\/ol>/);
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

test("caselles de tasca", () => {
  const h = render("- [ ] pendent\n- [x] fet");
  assert.match(h, /<li><input type="checkbox" disabled> pendent<\/li>/);
  assert.match(h, /<li><input type="checkbox" disabled checked> fet<\/li>/);
});

test("guions dins d'un paràgraf no són llistes; asteriscs de multiplicació no són cursiva", () => {
  assert.match(render("preu - iva"), /<p>preu - iva<\/p>/);
  assert.match(render("2 * 3 * 4"), /<p>2 \* 3 \* 4<\/p>/);
});

test("ressaltat de sintaxi: paraules clau, cadenes, comentaris i números", () => {
  const h = render("```go\n// compta\nfunc Suma(a, b int) int {\n  return a + 42\n}\n```");
  assert.match(h, /<span class="hl-com">\/\/ compta<\/span>/);
  assert.match(h, /<span class="hl-kw">func<\/span>/);
  assert.match(h, /<span class="hl-kw">return<\/span>/);
  assert.match(h, /<span class="hl-num">42<\/span>/);
});

test("una paraula clau dins d'una cadena no es pinta com a clau", () => {
  const h = render('```js\nconst s = "return this";\n```');
  const dins = /<span class="hl-str">[^<]*return[^<]*<\/span>/.test(h);
  assert.ok(dins, "la cadena sencera ha d'anar en un sol span: " + h);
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
  img: ["class", "src", "alt", "loading", "referrerpolicy", "onerror"],
  a: ["href", "target", "rel", "class", "data-gregal-doc"],
  input: ["type", "disabled", "checked"],
  ol: ["start"], th: ["class"], td: ["class"], div: ["class"], table: ["class"], pre: ["class"], span: ["class"], button: ["class", "data-i18n"],
};
function nomesAtributsNostres(html, cas) {
  for (const { tag, noms, valors } of atributsDe(html)) {
    for (const n of noms) assert.ok((PERMESOS[tag] || []).includes(n), `atribut «${n}» inesperat a <${tag}> amb ${JSON.stringify(cas)}: ${html}`);
    // L'únic onerror que hi pot haver és el nostre, sencer.
    if ("onerror" in valors) assert.equal(valors.onerror, `"this.style.display='none'"`, `onerror alterat amb ${JSON.stringify(cas)}: ${html}`);
    // Cap enllaç ni imatge amb un esquema que no sigui http(s) o una ruta nostra.
    for (const n of ["href", "src"]) {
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
});

test("XSS: cap combinació de marques no deixa atributs que no siguin nostres", () => {
  const casos = [
    "![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "![x **onerror=alert(1)** y](https://x.invalid/y.png)",
    "![_a_ onload=alert(1) _b_](https://x.invalid/y.png)",
    "![`codi` https://e.com/ onerror=alert(1)](https://x.invalid/y.png)",
    "[text https://e.com/onmouseover=alert(1)//](https://x.invalid/)",
    "[t](https://x.invalid/**onmouseover=alert(1)**)",
    "[t](https://x.invalid/_a_onmouseover=alert(1)_b_)",
    "[t](https://x.invalid/~~a~~)",
    "[t](/api/winds/doc?name=a&x=https://e.com/onclick=alert(1)//)",
    "[t](/api/office/download?id=1 https://e.com/onclick=alert(1))",
    "https://x.invalid/**a**/onmouseover=alert(1)",
    "https://x.invalid/_a_ https://y.invalid/_b_",
    "[![a](https://x.invalid/i.png)](https://y.invalid/ onerror=alert(1))",
    "[a ![b https://e.com/onerror=alert(1)//](https://x.invalid/i.png) c](https://y.invalid/)",
    "- [x] ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "| a |\n|---|\n| ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png) |",
    "# ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    "> ![a https://e.com/onerror=alert(1)//](https://x.invalid/y.png)",
    '![a" onerror="alert(1)](https://x.invalid/y.png)',
    '[t](https://x.invalid/"onmouseover="alert(1))',
    "![a](https://x.invalid/y.png'onerror='alert(1))",
    "<<H0>> ![a](https://x.invalid/y.png) <<H1>> <<B0<<B",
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
  assert.equal(render("![Un gat & un gos](https://example.com/gat.png)"),
    '<p><img class="md-img" src="https://example.com/gat.png" alt="Un gat &amp; un gos" loading="lazy" referrerpolicy="no-referrer" onerror="this.style.display=\'none\'"></p>');
  assert.equal(render("[`codi`](https://example.com) i *cursiva*[enllaç](https://example.com)*més*"),
    '<p><a href="https://example.com" target="_blank" rel="noopener noreferrer"><code>codi</code></a> i <i>cursiva</i><a href="https://example.com" target="_blank" rel="noopener noreferrer">enllaç</a><i>més</i></p>');
  assert.doesNotMatch(render("**a** `b` [c](https://d.example) ![e](https://f.example/g.png) https://h.example"), /<<H|>>/);
});
