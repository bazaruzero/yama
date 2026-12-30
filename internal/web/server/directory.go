package server

import (
	"cmp"
	"log/slog"
	"net/http"
	"slices"

	"github.com/bazaruzero/yama/internal/web/agent"
	"github.com/bazaruzero/yama/internal/web/config"
)

// Directory serves the agent list and all configured dashboards.
type Directory struct {
	*frontend
	mux             *http.ServeMux
	checkSlots      chan struct{}
	agents          []agentView
	intervalSeconds float64
}

type agentView struct {
	ID, Description, Environment, Group, Endpoint, URL, SelfURL string
}

type directoryView struct {
	WebEndpoint     string
	IntervalSeconds float64
	Agents          []agentView
}

// NewDirectory takes a validated configuration and the resolved graphs by ID.
// Each exact route closes over its configured client, never a request host.
func NewDirectory(cfg config.SystemConfig, graphs map[string]config.GraphsConfig, log *slog.Logger) (*Directory, error) {
	f, err := newFrontend(log)
	if err != nil {
		return nil, err
	}
	d := &Directory{
		frontend:        f,
		mux:             http.NewServeMux(),
		checkSlots:      make(chan struct{}, maxConcurrentChecks),
		intervalSeconds: cfg.Refresh.EffectiveAgentHealthcheckInterval().Seconds(),
	}
	for id, a := range cfg.Agents {
		client := agent.NewClient(a.Host, a.Port, a.EffectiveTimeout())
		set := graphs[id]
		s := f.dashboard(id, config.SystemConfig{Agent: a, Refresh: cfg.Refresh, Export: cfg.Export}, set.Graphs, client)
		s.categories = set.Categories
		s.prefix = "/agents/" + id
		s.register(d.mux)
		d.registerStatus(s)
		d.agents = append(d.agents, agentView{
			ID: id, Description: a.Description, Environment: a.Environment, Group: a.Group,
			Endpoint: s.agentHost, URL: s.prefix + "/", SelfURL: s.prefix + "/self-monitoring",
		})
	}
	slices.SortFunc(d.agents, func(a, b agentView) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(a.ID, b.ID))
	})
	d.mux.Handle("GET /static/", staticHandler())
	d.mux.HandleFunc("GET /{$}", d.index)
	d.mux.HandleFunc("GET /chart", d.index)
	if len(d.agents) == 1 {
		d.mux.HandleFunc("GET /panels/{name}", d.index)
		d.mux.HandleFunc("GET /banner", d.index)
	}
	return d, nil
}

// Handler returns the directory, dashboard and static asset routes.
func (d *Directory) Handler() http.Handler { return d.mux }

func (d *Directory) index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	agents := d.agents
	if r.URL.Path != "/" || r.URL.RawQuery != "" {
		// Carry the original query unchanged through legacy bookmark selection.
		target := r.URL.RequestURI()[1:]
		if len(agents) == 1 {
			http.Redirect(w, r, agents[0].URL+target, http.StatusFound)
			return
		}
		agents = slices.Clone(agents)
		for i := range agents {
			agents[i].URL += target
		}
	}
	d.render(w, r, 200, "agents.tmpl", directoryView{WebEndpoint: d.endpoint(r), IntervalSeconds: d.intervalSeconds, Agents: agents})
}
