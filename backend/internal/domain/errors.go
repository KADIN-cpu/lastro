package domain

import (
	"errors"
	"sort"
	"strings"
)

var (
	ErrNotFound           = errors.New("registro não encontrado")
	ErrConflict           = errors.New("registro já existe")
	ErrInsufficientStock  = errors.New("saldo insuficiente em estoque")
	ErrInvalidTransition  = errors.New("mudança de status não permitida")
	ErrInvalidCredentials = errors.New("e-mail ou senha inválidos")
	ErrForbidden          = errors.New("permissão insuficiente")
	ErrPendingApproval    = errors.New("seu acesso aguarda aprovação do responsável")
	ErrAccessDenied       = errors.New("acesso não autorizado; fale com o responsável pelo sistema")
)

// ValidationError carries field-level messages so the client can show them
// next to each input instead of a generic banner.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	keys := make([]string, 0, len(e.Fields))
	for k := range e.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+e.Fields[k])
	}
	return "dados inválidos (" + strings.Join(parts, "; ") + ")"
}

// validator accumulates errors; err() returns nil when nothing was added.
type validator map[string]string

func (v validator) add(field, msg string) {
	if _, exists := v[field]; !exists {
		v[field] = msg
	}
}

func (v validator) check(ok bool, field, msg string) {
	if !ok {
		v.add(field, msg)
	}
}

func (v validator) err() error {
	if len(v) == 0 {
		return nil
	}
	return &ValidationError{Fields: v}
}
