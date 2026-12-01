package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"lastro/internal/auth"
	"lastro/internal/domain"
)

// ---- auth ----

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      domain.User `json:"user"`
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decode(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	user, err := a.store.UserByEmail(r.Context(), strings.ToLower(strings.TrimSpace(req.Email)))
	if errors.Is(err, domain.ErrNotFound) {
		// Hash anyway so response time doesn't reveal which e-mails exist.
		auth.WasteCompare(req.Password)
		fail(w, r, domain.ErrInvalidCredentials)
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	// Check the password before revealing anything about the account state.
	if user.PasswordHash == "" || !auth.CheckPassword(user.PasswordHash, req.Password) {
		fail(w, r, domain.ErrInvalidCredentials)
		return
	}
	if err := user.CanSignIn(); err != nil {
		fail(w, r, err)
		return
	}
	token, exp, err := a.tokens.Issue(user)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, loginResponse{Token: token, ExpiresAt: exp, User: user})
}

func (a *API) me(w http.ResponseWriter, r *http.Request) {
	user, err := a.store.UserByID(r.Context(), claimsFrom(r.Context()).UserID())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// ---- dashboard & audit ----

func (a *API) dashboard(w http.ResponseWriter, r *http.Request) {
	d, err := a.store.Dashboard(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (a *API) listAudit(w http.ResponseWriter, r *http.Request) {
	p := pageFrom(r)
	items, total, err := a.store.ListAudit(r.Context(), p)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeList(w, items, p, total)
}

// ---- products ----

func productFilter(r *http.Request) domain.ProductFilter {
	q := r.URL.Query()
	return domain.ProductFilter{
		Query:    q.Get("q"),
		Category: q.Get("category"),
		LowOnly:  q.Get("low") == "true",
		Page:     pageFrom(r),
	}
}

func (a *API) listProducts(w http.ResponseWriter, r *http.Request) {
	f := productFilter(r)
	items, total, err := a.store.ListProducts(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeList(w, items, f.Page, total)
}

func (a *API) exportProducts(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.AllProducts(r.Context(), productFilter(r))
	if err != nil {
		fail(w, r, err)
		return
	}
	filename := fmt.Sprintf("estoque-%s.csv", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	// BOM + semicolon so Excel in pt-BR opens it without the import wizard.
	_, _ = w.Write([]byte("\uFEFF"))
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	_ = cw.Write([]string{"SKU", "Produto", "Categoria", "Unidade", "Saldo", "Mínimo", "Custo unitário", "Valor em estoque", "Fornecedor", "Situação"})
	for _, p := range items {
		supplier := ""
		if p.SupplierName != nil {
			supplier = *p.SupplierName
		}
		status := "Ativo"
		if !p.Active {
			status = "Inativo"
		}
		_ = cw.Write([]string{
			p.SKU, p.Name, p.Category, p.Unit,
			strconv.Itoa(p.Quantity), strconv.Itoa(p.MinStock),
			centsBR(p.CostCents), centsBR(p.StockValueCents()),
			supplier, status,
		})
	}
	cw.Flush()
}

// centsBR formats 123456 as "1234,56" (decimal comma, no thousands mark).
func centsBR(c int64) string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d,%02d", sign, c/100, c%100)
}

func (a *API) categories(w http.ResponseWriter, r *http.Request) {
	cats, err := a.store.Categories(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": cats, "units": domain.Units})
}

func (a *API) getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	p, err := a.store.ProductByID(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (a *API) productMovements(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	f := domain.MovementFilter{ProductID: id, Page: pageFrom(r)}
	items, total, err := a.store.ListMovements(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeList(w, items, f.Page, total)
}

func (a *API) createProduct(w http.ResponseWriter, r *http.Request) {
	var in domain.ProductInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	p, err := a.store.CreateProduct(r.Context(), actor(r), in)
	if errors.Is(err, domain.ErrConflict) {
		err = fieldErr("sku", "já existe um produto com este SKU")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (a *API) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var in domain.ProductInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	p, err := a.store.UpdateProduct(r.Context(), actor(r), id, in)
	if errors.Is(err, domain.ErrConflict) {
		err = fieldErr("sku", "já existe um produto com este SKU")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// ---- movements ----

func (a *API) listMovements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	productID, _ := strconv.ParseInt(q.Get("product_id"), 10, 64)
	f := domain.MovementFilter{ProductID: productID, Type: domain.MovementType(q.Get("type")), Page: pageFrom(r)}
	items, total, err := a.store.ListMovements(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeList(w, items, f.Page, total)
}

func (a *API) createMovement(w http.ResponseWriter, r *http.Request) {
	var in domain.MovementInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	m, err := a.store.RecordMovement(r.Context(), actor(r), in)
	if errors.Is(err, domain.ErrInsufficientStock) {
		err = fieldErr("quantity", "quantidade maior que o saldo disponível")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// ---- suppliers ----

func (a *API) listSuppliers(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.ListSuppliers(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listBody[domain.Supplier]{Data: items})
}

func (a *API) getSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	s, err := a.store.SupplierByID(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

func (a *API) createSupplier(w http.ResponseWriter, r *http.Request) {
	var in domain.SupplierInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	s, err := a.store.CreateSupplier(r.Context(), actor(r), in)
	if errors.Is(err, domain.ErrConflict) {
		err = fieldErr("cnpj", "CNPJ já cadastrado")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, s)
}

func (a *API) updateSupplier(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var in domain.SupplierInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	s, err := a.store.UpdateSupplier(r.Context(), actor(r), id, in)
	if errors.Is(err, domain.ErrConflict) {
		err = fieldErr("cnpj", "CNPJ já cadastrado")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s)
}

// ---- purchase orders ----

func (a *API) listOrders(w http.ResponseWriter, r *http.Request) {
	status := domain.OrderStatus(r.URL.Query().Get("status"))
	if status != "" && !status.Valid() {
		fail(w, r, fieldErr("status", "status inválido"))
		return
	}
	f := domain.OrderFilter{Status: status, Page: pageFrom(r)}
	items, total, err := a.store.ListOrders(r.Context(), f)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeList(w, items, f.Page, total)
}

func (a *API) getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	o, err := a.store.OrderByID(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	var in domain.OrderInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	o, err := a.store.CreateOrder(r.Context(), actor(r), in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (a *API) updateOrder(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var in domain.OrderInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	o, err := a.store.UpdateOrder(r.Context(), actor(r), id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

var orderActions = map[string]domain.OrderStatus{
	"submit":  domain.OrderSubmitted,
	"approve": domain.OrderApproved,
	"reject":  domain.OrderDraft,
	"receive": domain.OrderReceived,
	"cancel":  domain.OrderCancelled,
}

func (a *API) transitionOrder(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	to, ok := orderActions[chi.URLParam(r, "action")]
	if !ok {
		writeError(w, http.StatusNotFound, "not_found", "Ação desconhecida.")
		return
	}
	c := claimsFrom(r.Context())
	o, err := a.store.TransitionOrder(r.Context(), c.UserID(), c.Role, id, to)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// ---- users ----

func (a *API) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := a.store.ListUsers(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listBody[domain.User]{Data: users})
}

func (a *API) createUser(w http.ResponseWriter, r *http.Request) {
	var in domain.UserInput
	if err := decodeValid(w, r, &in); err != nil {
		fail(w, r, err)
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		fail(w, r, err)
		return
	}
	id := actor(r)
	u, err := a.store.CreateUser(r.Context(), &id, in, hash)
	if errors.Is(err, domain.ErrConflict) {
		err = fieldErr("email", "e-mail já cadastrado")
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (a *API) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := idParam(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	var p domain.UserPatch
	if err := decodeValid(w, r, &p); err != nil {
		fail(w, r, err)
		return
	}
	if id == actor(r) && ((p.Active != nil && !*p.Active) || (p.Role != nil && *p.Role != domain.RoleAdmin)) {
		fail(w, r, fieldErr("role", "você não pode remover o próprio acesso de administrador"))
		return
	}
	u, err := a.store.UpdateUser(r.Context(), actor(r), id, p)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// ---- helpers ----

type normalizer interface{ Normalize() }
type validatable interface{ Validate() error }

// decodeValid parses JSON, normalizes (trim, upper-case...) and validates.
func decodeValid(w http.ResponseWriter, r *http.Request, dst validatable) error {
	if err := decode(w, r, dst); err != nil {
		return err
	}
	if n, ok := dst.(normalizer); ok {
		n.Normalize()
	}
	return dst.Validate()
}

func actor(r *http.Request) int64 { return claimsFrom(r.Context()).UserID() }

func fieldErr(field, msg string) error {
	return &domain.ValidationError{Fields: map[string]string{field: msg}}
}
