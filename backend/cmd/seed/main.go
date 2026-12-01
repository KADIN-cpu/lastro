// Command seed fills an empty database with realistic demo data:
// three users (one per role), suppliers, products, a month of stock
// movements and purchase orders in every status.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"

	"lastro/internal/auth"
	"lastro/internal/config"
	"lastro/internal/domain"
	"lastro/internal/store/postgres"
)

const demoPassword = "lastro123"

func main() {
	if err := run(); err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	store, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		return err
	}
	if n, _ := store.CountUsers(ctx); n > 0 {
		slog.Info("database already has users; seed skipped")
		return nil
	}

	hash, err := auth.HashPassword(demoPassword)
	if err != nil {
		return err
	}
	users := map[domain.Role]domain.User{}
	for _, u := range []domain.UserInput{
		{Name: "Marina Couto", Email: "admin@lastro.dev", Role: domain.RoleAdmin},
		{Name: "Rafael Tanaka", Email: "gestor@lastro.dev", Role: domain.RoleManager},
		{Name: "Joana Ribeiro", Email: "estoque@lastro.dev", Role: domain.RoleOperator},
	} {
		created, err := store.CreateUser(ctx, nil, u, hash)
		if err != nil {
			return fmt.Errorf("user %s: %w", u.Email, err)
		}
		users[u.Role] = created
	}
	admin, manager, operator := users[domain.RoleAdmin].ID, users[domain.RoleManager].ID, users[domain.RoleOperator].ID

	suppliers := []domain.SupplierInput{
		{Name: "Ferragens Paulista Ltda", CNPJ: "48291537000184", Email: "vendas@ferragenspaulista.com.br", Phone: "1133224455", ContactName: "Sérgio Alves", LeadDays: 5},
		{Name: "Papelaria Central Distribuidora", CNPJ: "73920461000156", Email: "pedidos@papelcentral.com.br", Phone: "1140028922", ContactName: "Lúcia Prado", LeadDays: 3},
		{Name: "Limpeza Total Comércio", CNPJ: "26401855000118", Email: "comercial@limpezatotal.com.br", Phone: "21988776655", ContactName: "André Moura", LeadDays: 7},
		{Name: "EPI Brasil Segurança", CNPJ: "91573628000131", Email: "atendimento@epibrasil.com.br", Phone: "3132109876", ContactName: "Carla Nunes", LeadDays: 10},
	}
	supplierIDs := make([]int64, len(suppliers))
	for i, s := range suppliers {
		created, err := store.CreateSupplier(ctx, manager, s)
		if err != nil {
			return fmt.Errorf("supplier %s: %w", s.Name, err)
		}
		supplierIDs[i] = created.ID
	}

	type seedProduct struct {
		in       domain.ProductInput
		initial  int
		supplier int
	}
	products := []seedProduct{
		{domain.ProductInput{SKU: "FIX-M8-40", Name: "Parafuso sextavado M8x40 zincado", Category: "Fixação", Unit: "UN", MinStock: 200, CostCents: 38}, 1450, 0},
		{domain.ProductInput{SKU: "FIX-PORCA-M8", Name: "Porca sextavada M8", Category: "Fixação", Unit: "UN", MinStock: 200, CostCents: 12}, 160, 0},
		{domain.ProductInput{SKU: "FIX-BUCHA-8", Name: "Bucha de nylon 8 mm", Category: "Fixação", Unit: "PCT", MinStock: 20, CostCents: 690}, 42, 0},
		{domain.ProductInput{SKU: "FER-TRENA-5M", Name: "Trena emborrachada 5 m", Category: "Ferramentas", Unit: "UN", MinStock: 4, CostCents: 2790}, 9, 0},
		{domain.ProductInput{SKU: "FER-BROCA-6", Name: "Broca para concreto 6 mm", Category: "Ferramentas", Unit: "UN", MinStock: 10, CostCents: 850}, 6, 0},
		{domain.ProductInput{SKU: "ESC-A4-500", Name: "Papel sulfite A4 75 g, resma 500 fls", Category: "Escritório", Unit: "PCT", MinStock: 30, CostCents: 2490}, 74, 1},
		{domain.ProductInput{SKU: "ESC-CANETA-AZ", Name: "Caneta esferográfica azul, caixa c/ 50", Category: "Escritório", Unit: "CX", MinStock: 4, CostCents: 3590}, 3, 1},
		{domain.ProductInput{SKU: "ESC-TONER-85A", Name: "Toner compatível 85A", Category: "Escritório", Unit: "UN", MinStock: 6, CostCents: 6900}, 11, 1},
		{domain.ProductInput{SKU: "ESC-ETIQ-A4", Name: "Etiqueta adesiva A4, 100 folhas", Category: "Escritório", Unit: "CX", MinStock: 5, CostCents: 4390}, 5, 1},
		{domain.ProductInput{SKU: "LIM-DETERG-5L", Name: "Detergente neutro 5 L", Category: "Limpeza", Unit: "UN", MinStock: 12, CostCents: 1890}, 31, 2},
		{domain.ProductInput{SKU: "LIM-PAPEL-TOAL", Name: "Papel toalha interfolha, fardo", Category: "Limpeza", Unit: "PCT", MinStock: 15, CostCents: 6290}, 8, 2},
		{domain.ProductInput{SKU: "LIM-SACO-100L", Name: "Saco de lixo 100 L, rolo c/ 100", Category: "Limpeza", Unit: "RL", MinStock: 10, CostCents: 4150}, 22, 2},
		{domain.ProductInput{SKU: "LIM-ALCOOL-70", Name: "Álcool 70% 1 L", Category: "Limpeza", Unit: "L", MinStock: 24, CostCents: 990}, 57, 2},
		{domain.ProductInput{SKU: "EPI-LUVA-G", Name: "Luva nitrílica tamanho G, caixa c/ 100", Category: "EPI", Unit: "CX", MinStock: 8, CostCents: 3890}, 14, 3},
		{domain.ProductInput{SKU: "EPI-OCULOS", Name: "Óculos de proteção incolor", Category: "EPI", Unit: "UN", MinStock: 15, CostCents: 1150}, 12, 3},
		{domain.ProductInput{SKU: "EPI-PROT-AUR", Name: "Protetor auricular tipo plug", Category: "EPI", Unit: "UN", MinStock: 50, CostCents: 145}, 230, 3},
		{domain.ProductInput{SKU: "EPI-BOTINA-42", Name: "Botina de segurança nº 42", Category: "EPI", Unit: "UN", MinStock: 3, CostCents: 11900}, 2, 3},
		{domain.ProductInput{SKU: "EMB-FITA-48", Name: "Fita adesiva transparente 48 mm x 100 m", Category: "Embalagem", Unit: "RL", MinStock: 24, CostCents: 690}, 96, 1},
		{domain.ProductInput{SKU: "EMB-CAIXA-M", Name: "Caixa de papelão média 40x30x25", Category: "Embalagem", Unit: "UN", MinStock: 100, CostCents: 420}, 340, 1},
		{domain.ProductInput{SKU: "EMB-PLAST-BOLHA", Name: "Plástico bolha 1,20 x 100 m", Category: "Embalagem", Unit: "RL", MinStock: 2, CostCents: 15900}, 4, 1},
	}

	rng := rand.New(rand.NewPCG(42, 7))
	productIDs := make([]int64, len(products))
	for i, sp := range products {
		sid := supplierIDs[sp.supplier]
		sp.in.SupplierID = &sid
		sp.in.Normalize()
		created, err := store.CreateProduct(ctx, manager, sp.in)
		if err != nil {
			return fmt.Errorf("product %s: %w", sp.in.SKU, err)
		}
		productIDs[i] = created.ID

		// Opening balance plus some daily consumption.
		opening := sp.initial + sp.initial/2
		if _, err := store.RecordMovement(ctx, operator, domain.MovementInput{
			ProductID: created.ID, Type: domain.MovementIn, Quantity: opening, Reason: "Saldo de implantação",
		}); err != nil {
			return err
		}
		remaining := opening - sp.initial
		for remaining > 0 {
			qty := 1 + rng.IntN(max(1, remaining/3+1))
			qty = min(qty, remaining)
			if _, err := store.RecordMovement(ctx, operator, domain.MovementInput{
				ProductID: created.ID, Type: domain.MovementOut, Quantity: qty, Reason: pick(rng, consumptionReasons),
			}); err != nil {
				return err
			}
			remaining -= qty
		}
	}

	orders := []struct {
		supplier int
		items    []domain.OrderItemInput
		path     []domain.OrderStatus
		by       int64
	}{
		{0, []domain.OrderItemInput{{ProductID: productIDs[1], Quantity: 500, UnitCostCents: 12}, {ProductID: productIDs[4], Quantity: 20, UnitCostCents: 820}}, []domain.OrderStatus{domain.OrderSubmitted}, operator},
		{1, []domain.OrderItemInput{{ProductID: productIDs[6], Quantity: 10, UnitCostCents: 3490}}, []domain.OrderStatus{domain.OrderSubmitted, domain.OrderApproved}, operator},
		{2, []domain.OrderItemInput{{ProductID: productIDs[10], Quantity: 30, UnitCostCents: 6190}}, []domain.OrderStatus{domain.OrderSubmitted, domain.OrderApproved, domain.OrderReceived}, operator},
		{3, []domain.OrderItemInput{{ProductID: productIDs[16], Quantity: 6, UnitCostCents: 11900}, {ProductID: productIDs[14], Quantity: 30, UnitCostCents: 1090}}, nil, operator},
		{1, []domain.OrderItemInput{{ProductID: productIDs[7], Quantity: 4, UnitCostCents: 7200}}, []domain.OrderStatus{domain.OrderCancelled}, manager},
	}
	for _, o := range orders {
		created, err := store.CreateOrder(ctx, o.by, domain.OrderInput{SupplierID: supplierIDs[o.supplier], Items: o.items})
		if err != nil {
			return err
		}
		for _, to := range o.path {
			actorID, role := operator, domain.RoleOperator
			if to == domain.OrderApproved || to == domain.OrderCancelled {
				actorID, role = manager, domain.RoleManager
			}
			if _, err := store.TransitionOrder(ctx, actorID, role, created.ID, to); err != nil {
				return fmt.Errorf("order %s -> %s: %w", created.Code, to, err)
			}
		}
	}
	// Access requests: one AD user already approved, one waiting, and a
	// self-service request, so the approval queue has something in it.
	ana, err := store.FindOrRequestExternal(ctx, domain.ExternalIdentity{
		Provider: domain.ProviderLDAP, ExternalID: "uid:ana.souza", Name: "Ana Souza", Email: "ana.souza@lastro.dev",
	})
	if err != nil {
		return fmt.Errorf("ldap user: %w", err)
	}
	if _, err := store.ReviewAccess(ctx, admin, ana.ID, domain.ReviewInput{Approve: true, Role: domain.RoleOperator}); err != nil {
		return err
	}
	if _, err := store.FindOrRequestExternal(ctx, domain.ExternalIdentity{
		Provider: domain.ProviderLDAP, ExternalID: "uid:carlos.mendes", Name: "Carlos Mendes", Email: "carlos.mendes@lastro.dev",
	}); err != nil {
		return fmt.Errorf("ldap request: %w", err)
	}
	if _, err := store.RegisterUser(ctx, domain.RegisterInput{
		Name: "Bruno Azevedo", Email: "bruno.azevedo@lastro.dev",
		Note: "Novo auxiliar do almoxarifado da filial Campinas", Password: demoPassword,
	}, hash); err != nil {
		return fmt.Errorf("access request: %w", err)
	}

	// Everything above happened "now"; spread it over two weeks so the
	// dashboard chart and history read like a real operation.
	if err := store.SpreadDemoTimestamps(ctx, 14); err != nil {
		return err
	}

	slog.Info("seed complete", "password", demoPassword,
		"users", "admin@lastro.dev, gestor@lastro.dev, estoque@lastro.dev",
		"ad_users", "ana.souza (aprovada), carlos.mendes (pendente), bruna.lima (primeiro acesso) / senha Lastro@2026")
	return nil
}

var consumptionReasons = []string{
	"Requisição manutenção", "Requisição administrativo", "Consumo linha 2",
	"Requisição expedição", "Reposição copa", "Uso em obra interna",
}

func pick(rng *rand.Rand, list []string) string { return list[rng.IntN(len(list))] }
