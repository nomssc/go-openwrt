//                           _
//   ___ ____  ______ ______(_)
//  / _ `/ _ \/___/ // / __/ /
//  \_, /\___/    \_,_/\__/_/
// /___/
//

package uci

import (
	"context"
	"errors"
	"fmt"
	"github.com/nomssc/go-openwrt/uci/internal/utility"
	"strings"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrProcessingFailure = errors.New("processing failure")
	ErrEmptyResult       = errors.New("empty result")
)

type Processor interface {
	ManageContext(ctx context.Context, command string, path []string) error
	CreateContext(ctx context.Context, path string, value string) (string, error)
	DeleteContext(ctx context.Context, path []string) error
	ChangeContext(ctx context.Context, command string, path []string, value string) error
	ViewContext(ctx context.Context, command string, path []string, delimit bool) (string, error)
}

type Connector interface {
	CloseContext(ctx context.Context) error
	Route() []string
	PrepareRemote(arguments []string) []string
	ClearSymbols(value string) string
	Delimit() string
}

type UCI struct {
	utility Processor

	connection Connector

	target string
}

func New(target string, connection Connector) *UCI {
	uci := &UCI{
		utility: utility.New(connection),

		connection: connection,

		target: target,
	}

	return uci
}

func (u *UCI) CloseContext(ctx context.Context) error {
	return u.connection.CloseContext(ctx)
}

func (u *UCI) CommitContext(ctx context.Context, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.ManageContext(ctx, "commit", append([]string{u.target}, path...))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) RevertContext(ctx context.Context, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.ManageContext(ctx, "revert", append([]string{u.target}, path...))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) AddContext(ctx context.Context, tt string) (string, error) {
	if strings.TrimSpace(u.target) == "" {
		return "", fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if strings.TrimSpace(tt) == "" {
		return "", fmt.Errorf("%w, unusable type", ErrInvalidInput)
	}

	raw, err := u.utility.CreateContext(ctx, u.target, tt)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	name, ok := toValue(raw)
	if !ok {
		return "", fmt.Errorf("%w, no name received", ErrEmptyResult)
	}

	return strings.Join(name, ""), nil
}

func (u *UCI) DeleteContext(ctx context.Context, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.DeleteContext(ctx, append([]string{u.target}, path...))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) SetContext(ctx context.Context, value string, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, unusable value", ErrInvalidInput)
	}
	if len(path) == 0 || len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.ChangeContext(ctx, "set", append([]string{u.target}, path...), value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) AddListContext(ctx context.Context, value string, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, unusable value", ErrInvalidInput)
	}
	if len(path) != 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.ChangeContext(ctx, "add_list", append([]string{u.target}, path...), value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) DeleteListContext(ctx context.Context, value string, path ...string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, unusable value", ErrInvalidInput)
	}
	if len(path) != 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	err := u.utility.ChangeContext(ctx, "del_list", append([]string{u.target}, path...), value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) ShowContext(ctx context.Context, path ...string) (Poly, error) {
	if strings.TrimSpace(u.target) == "" {
		return Poly{}, fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) > 2 {
		return Poly{}, fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	raw, err := u.utility.ViewContext(ctx, "show", append([]string{u.target}, path...), false)
	if err != nil {
		return Poly{}, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	poly, ok := toPoly(raw)
	if !ok {
		return Poly{}, fmt.Errorf("%w, no entries received", ErrEmptyResult)
	}

	return poly, nil
}

func (u *UCI) GetContext(ctx context.Context, path ...string) ([]string, error) {
	if strings.TrimSpace(u.target) == "" {
		return nil, fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) == 0 || len(path) > 2 {
		return nil, fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	raw, err := u.utility.ViewContext(ctx, "show", append([]string{u.target}, path...), false)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	switch len(path) {
	case 1:
		tt, ok := toType(raw)
		if !ok {
			return nil, fmt.Errorf("%w, no type received", ErrEmptyResult)
		}

		return []string{tt}, nil
	case 2:
		value, ok := toValue(raw)
		if !ok {
			return nil, fmt.Errorf("%w, no value received", ErrEmptyResult)
		}

		return value, nil
	}

	return nil, nil
}
