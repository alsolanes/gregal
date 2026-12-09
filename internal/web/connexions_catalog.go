package web

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gregal/internal/config"
	"gregal/internal/connexions"
	"gregal/internal/mcp"
)

// catalogEntry és un servei del catàleg de connexions: un servidor MCP remot
// conegut que fa OAuth amb registre dinàmic de clients, de manera que
// connectar-lo és un toc (no cal que ningú registri cap client). Comprovat
// amb les metadades públiques de cada servei (.well-known).
type catalogEntry struct {
	ID        string // també el nom del servidor al config.yaml
	Name      string
	URL       string
	Transport string // "" (http) o "sse"
	Category  string // productivity | design | dev | business
	Featured  bool
	CA, EN    string // què hi pot fer el vent
	Color     string // el color de la rajola (sense logotips: la inicial en aquest color)
}

var connectorCatalog = []catalogEntry{
	{"notion", "Notion", "https://mcp.notion.com/mcp", "", "productivity", true, "Llegeix i escriu pàgines i bases de dades", "Read and write pages and databases", "#191919"},
	{"todoist", "Todoist", "https://ai.todoist.net/mcp", "", "productivity", true, "Tasques, projectes i terminis", "Tasks, projects and due dates", "#E44332"},
	{"atlassian", "Jira i Confluence", "https://mcp.atlassian.com/v1/mcp", "", "productivity", true, "Tiquets de Jira i pàgines de Confluence", "Jira issues and Confluence pages", "#1868DB"},
	{"linear", "Linear", "https://mcp.linear.app/mcp", "", "productivity", true, "Incidències, projectes i cicles", "Issues, projects and cycles", "#5E6AD2"},
	{"airtable", "Airtable", "https://mcp.airtable.com/mcp", "", "productivity", false, "Bases i taules", "Bases and tables", "#18BFFF"},
	{"clickup", "ClickUp", "https://mcp.clickup.com/mcp", "", "productivity", false, "Tasques, documents i espais", "Tasks, docs and spaces", "#7B68EE"},
	{"miro", "Miro", "https://mcp.miro.com/", "", "productivity", false, "Taulers i notes adhesives", "Boards and sticky notes", "#FFD02F"},
	{"dropbox", "Dropbox", "https://mcp.dropbox.com/mcp", "", "productivity", false, "Fitxers i carpetes", "Files and folders", "#0061FE"},
	{"zapier", "Zapier", "https://mcp.zapier.com/api/mcp/mcp", "", "productivity", false, "Milers d'apps a través dels teus Zaps", "Thousands of apps through your Zaps", "#FF4F00"},
	{"figma", "Figma", "https://mcp.figma.com/mcp", "", "design", true, "Fitxers, marcs i comentaris de disseny", "Design files, frames and comments", "#A259FF"},
	{"canva", "Canva", "https://mcp.canva.com/mcp", "", "design", true, "Dissenys, plantilles i exportacions", "Designs, templates and exports", "#00C4CC"},
	{"webflow", "Webflow", "https://mcp.webflow.com/mcp", "", "design", false, "Llocs, pàgines i continguts", "Sites, pages and content", "#146EF5"},
	{"wix", "Wix", "https://mcp.wix.com/mcp", "", "design", false, "El teu lloc i la botiga", "Your site and store", "#116DFF"},
	{"sentry", "Sentry", "https://mcp.sentry.dev/mcp", "", "dev", false, "Errors i incidències de producció", "Production errors and issues", "#362D59"},
	{"vercel", "Vercel", "https://mcp.vercel.com", "", "dev", false, "Desplegaments, projectes i registres", "Deployments, projects and logs", "#000000"},
	{"cloudflare", "Cloudflare", "https://mcp.cloudflare.com/mcp", "", "dev", false, "Comptes, dominis i Workers", "Accounts, domains and Workers", "#F38020"},
	{"supabase", "Supabase", "https://mcp.supabase.com/mcp", "", "dev", false, "Projectes, taules i SQL", "Projects, tables and SQL", "#3ECF8E"},
	{"huggingface", "Hugging Face", "https://huggingface.co/mcp", "", "dev", false, "Models, conjunts de dades i espais", "Models, datasets and spaces", "#FFD21E"},
	{"context7", "Context7", "https://mcp.context7.com/mcp", "", "dev", false, "Documentació al dia de llibreries", "Up-to-date library docs", "#059669"},
	{"stripe", "Stripe", "https://mcp.stripe.com", "", "business", false, "Pagaments, clients i factures", "Payments, customers and invoices", "#635BFF"},
	{"paypal", "PayPal", "https://mcp.paypal.com/mcp", "", "business", false, "Transaccions i factures", "Transactions and invoices", "#003087"},
	{"square", "Square", "https://mcp.squareup.com/sse", "sse", "business", false, "Comandes, catàleg i pagaments", "Orders, catalogue and payments", "#006AFF"},
	{"intercom", "Intercom", "https://mcp.intercom.com/mcp", "", "business", false, "Converses i contactes de clients", "Customer conversations and contacts", "#1F8DED"},
}

func catalogByID(id string) (catalogEntry, bool) {
	for _, e := range connectorCatalog {
		if e.ID == id {
			return e, true
		}
	}
	return catalogEntry{}, false
}

// sameEndpoint compara dues URL de servidor sense la barra final ni majúscules al host.
func sameEndpoint(a, b string) bool {
	norm := func(raw string) string {
		u, err := url.Parse(strings.TrimSpace(raw))
		if err != nil {
			return strings.TrimRight(strings.TrimSpace(raw), "/")
		}
		return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host) + strings.TrimRight(u.Path, "/")
	}
	return norm(a) == norm(b)
}

// catalogProvider és el nom del servidor configurat que apunta a l'entrada
// (el seu id, o qualsevol altre nom que l'administrador li hagi posat).
func (s *Server) catalogProvider(e catalogEntry) (string, bool) {
	m := s.mcpManager()
	for _, n := range m.RemoteServers() {
		if srv, ok := m.RemoteServer(n); ok && sameEndpoint(srv.URL, e.URL) {
			return n, true
		}
	}
	return "", false
}

// canManageServer: sense comptes (un sol usuari) o l'administrador.
func canManageServer(r *http.Request) bool {
	u := userFrom(r)
	return u == nil || u.Admin
}

// connexioDirectory és el catàleg per a la pantalla: cada servei amb el
// proveïdor configurat (si ja hi és) i si aquest compte ja l'hi té connectat.
func (s *Server) connexioDirectory(r *http.Request) []map[string]any {
	accounts := map[string]bool{}
	for _, c := range s.connexioStore().List() {
		if c.Service == connexions.ServiceMCP && c.Status != connexions.Disconnected {
			accounts[c.Provider] = true
		}
	}
	admin := canManageServer(r)
	out := make([]map[string]any, 0, len(connectorCatalog))
	for _, e := range connectorCatalog {
		provider, configured := s.catalogProvider(e)
		host := e.URL
		if u, err := url.Parse(e.URL); err == nil {
			host = u.Host
		}
		out = append(out, map[string]any{
			"id": e.ID, "name": e.Name, "ca": e.CA, "en": e.EN, "category": e.Category, "featured": e.Featured,
			"color": e.Color, "host": host, "configured": configured, "provider": provider,
			"added": configured && accounts[provider], "canAdd": configured || admin,
		})
	}
	return out
}

// ensureCatalogServer deixa l'entrada configurada (al config.yaml i al
// gestor) i en torna el nom. Sense permís de l'administrador, error.
func (s *Server) ensureCatalogServer(ctx context.Context, r *http.Request, e catalogEntry) (string, int, string) {
	if name, ok := s.catalogProvider(e); ok {
		return name, 0, ""
	}
	if !canManageServer(r) {
		return "", http.StatusForbidden, "needs_admin"
	}
	sc := config.MCPServerCfg{URL: e.URL, Transport: e.Transport}
	if err := config.ValidaMCP(e.ID, sc); err != nil {
		return "", http.StatusInternalServerError, err.Error()
	}
	s.mu.Lock()
	if s.cfg.MCP == nil {
		s.cfg.MCP = map[string]config.MCPServerCfg{}
	}
	// Un altre servidor amb el mateix nom: «notion-2», «notion-3»…
	name := e.ID
	for i := 2; ; i++ {
		if _, taken := s.cfg.MCP[name]; !taken {
			break
		}
		name = e.ID + "-" + strconv.Itoa(i)
	}
	s.cfg.MCP[name] = sc
	err := s.cfg.Save(s.cfgPath)
	if err != nil {
		delete(s.cfg.MCP, name)
	}
	s.mu.Unlock()
	if err != nil {
		return "", http.StatusInternalServerError, "not saved: " + err.Error()
	}
	// Sense el compte de ningú encara: el gestor el coneix i diu que cal autoritzar.
	addCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := s.mcpManager().Add(addCtx, name, mcp.ServerFromConfig(sc)); err != nil && !mcp.IsAuthRequired(err) {
		log.Printf("connexions: el catàleg ha afegit %s però encara no respon: %v", name, err)
	}
	return name, 0, ""
}
