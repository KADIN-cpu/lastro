// Package httpapi exposes the REST API consumed by the web client.
package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"lastro/internal/auth"
	"lastro/internal/domain"
)

// Store is everything the HTTP layer needs from persistence. Declaring it
// here (and not in the postgres package) lets tests swap in a fake.
type Store interface {
	Ping(ctx context.Context) error

	UserByEmail(ctx context.Context, email string) (domain.User, error)
	UserByID(ctx context.Context, id int64) (domain.User, error)
	ListUsers(ctx context.Context) ([]domain.User, error)
	CreateUser(ctx context.Context, actorID *int64, in domain.UserInput, hash string) (domain.User, error)
	UpdateUser(ctx context.Context, actorID, id int64, p domain.UserPatch) (domain.User, error)
	RegisterUser(ctx context.Context, in domain.RegisterInput, hash string) (domain.User, error)
	FindOrRequestExternal(ctx context.Context, id domain.ExternalIdentity) (domain.User, error)
	ListAccessRequests(ctx context.Context) ([]domain.User, error)
	ReviewAccess(ctx context.Context, actorID, id int64, in domain.ReviewInput) (domain.User, error)

	ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int, error)
	AllProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, error)
	ProductByID(ctx context.Context, id int64) (domain.Product, error)
	Categories(ctx context.Context) ([]string, error)
	CreateProduct(ctx context.Context, actorID int64, in domain.ProductInput) (domain.Product, error)
	UpdateProduct(ctx context.Context, actorID, id int64, in domain.ProductInput) (domain.Product, error)

	ListMovements(ctx context.Context, f domain.MovementFilter) ([]domain.Movement, int, error)
	RecordMovement(ctx context.Context, actorID int64, in domain.MovementInput) (domain.Movement, error)

	ListSuppliers(ctx context.Context, query string) ([]domain.Supplier, error)
	SupplierByID(ctx context.Context, id int64) (domain.Supplier, error)
	CreateSupplier(ctx context.Context, actorID int64, in domain.SupplierInput) (domain.Supplier, error)
	UpdateSupplier(ctx context.Context, actorID, id int64, in domain.SupplierInput) (domain.Supplier, error)

	ListOrders(ctx context.Context, f domain.OrderFilter) ([]domain.PurchaseOrder, int, error)
	OrderByID(ctx context.Context, id int64) (domain.PurchaseOrder, error)
	CreateOrder(ctx context.Context, actorID int64, in domain.OrderInput) (domain.PurchaseOrder, error)
	UpdateOrder(ctx context.Context, actorID, id int64, in domain.OrderInput) (domain.PurchaseOrder, error)
	TransitionOrder(ctx context.Context, actorID int64, role domain.Role, id int64, to domain.OrderStatus) (domain.PurchaseOrder, error)

	Dashboard(ctx context.Context) (domain.Dashboard, error)
	ListAudit(ctx context.Context, p domain.Page) ([]domain.AuditEntry, int, error)
}

type API struct {
	store     Store
	tokens    *auth.Tokens
	directory auth.Directory // nil when AD/LDAP is not configured
	entra     *auth.Entra    // nil when Entra ID is not configured
	appURL    string
	ldapLabel string
}

type Options struct {
	AllowedOrigins []string
	LoginLimit     int // attempts per minute per IP; 0 uses the default

	Directory auth.Directory
	LDAPLabel string // shown on the login screen, e.g. "EMPRESA"
	Entra     *auth.Entra
	AppURL    string // where the browser lands after Microsoft sign-in
}

func New(store Store, tokens *auth.Tokens, opts Options) http.Handler {
	api := &API{
		store:     store,
		tokens:    tokens,
		directory: opts.Directory,
		entra:     opts.Entra,
		appURL:    strings.TrimRight(opts.AppURL, "/"),
		ldapLabel: opts.LDAPLabel,
	}
	if opts.LoginLimit == 0 {
		opts.LoginLimit = 10
	}
	loginLimiter := newRateLimiter(opts.LoginLimit, time.Minute)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(requestLogger)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders)
	r.Use(cors(opts.AllowedOrigins))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/readyz", api.ready)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/auth/providers", api.providers)
		r.With(loginLimiter.middleware).Post("/auth/login", api.login)
		r.With(loginLimiter.middleware).Post("/auth/ldap", api.loginLDAP)
		r.With(loginLimiter.middleware).Post("/auth/register", api.register)
		r.Get("/auth/entra/login", api.entraLogin)
		r.Get("/auth/entra/callback", api.entraCallback)

		r.Group(func(r chi.Router) {
			r.Use(authenticate(tokens))

			r.Get("/auth/me", api.me)
			r.Get("/dashboard", api.dashboard)

			r.Route("/products", func(r chi.Router) {
				r.Get("/", api.listProducts)
				r.Get("/export.csv", api.exportProducts)
				r.Get("/categories", api.categories)
				r.Get("/{id}", api.getProduct)
				r.Get("/{id}/movements", api.productMovements)
				r.With(requireRole(domain.RoleManager)).Post("/", api.createProduct)
				r.With(requireRole(domain.RoleManager)).Put("/{id}", api.updateProduct)
			})

			r.Get("/movements", api.listMovements)
			r.Post("/movements", api.createMovement)

			r.Route("/suppliers", func(r chi.Router) {
				r.Get("/", api.listSuppliers)
				r.Get("/{id}", api.getSupplier)
				r.With(requireRole(domain.RoleManager)).Post("/", api.createSupplier)
				r.With(requireRole(domain.RoleManager)).Put("/{id}", api.updateSupplier)
			})

			r.Route("/purchase-orders", func(r chi.Router) {
				r.Get("/", api.listOrders)
				r.Post("/", api.createOrder)
				r.Get("/{id}", api.getOrder)
				r.Put("/{id}", api.updateOrder)
				r.Post("/{id}/{action}", api.transitionOrder)
			})

			r.With(requireRole(domain.RoleManager)).Get("/audit", api.listAudit)

			r.Route("/access-requests", func(r chi.Router) {
				r.Use(requireRole(domain.RoleManager))
				r.Get("/", api.listAccessRequests)
				r.Post("/{id}/review", api.reviewAccess)
			})

			r.Route("/users", func(r chi.Router) {
				r.Use(requireRole(domain.RoleAdmin))
				r.Get("/", api.listUsers)
				r.Post("/", api.createUser)
				r.Patch("/{id}", api.updateUser)
			})
		})
	})

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Rota não encontrada.")
	})
	return r
}

func (a *API) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := a.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", "banco de dados indisponível")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
