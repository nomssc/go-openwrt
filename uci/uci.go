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
	ProcessContext(ctx context.Context, query utility.Query) (string, error)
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

	query := utility.Query{
		Command: "commit",
		Keys:    append([]string{u.target}, path...),
	}

	_, err := u.utility.ProcessContext(ctx, query)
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

	query := utility.Query{
		Command: "revert",
		Keys:    append([]string{u.target}, path...),
	}

	_, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) AddContext(ctx context.Context, stype string) (string, error) {
	if strings.TrimSpace(u.target) == "" {
		return "", fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if strings.TrimSpace(stype) == "" {
		return "", fmt.Errorf("%w, unusable type", ErrInvalidInput)
	}

	query := utility.Query{
		Command: "add",
		Keys:    []string{u.target},
		Value:   stype,
	}

	lines, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	values := toValues(lines)
	if len(values) == 0 {
		return "", fmt.Errorf("%w, no section name received", ErrEmptyResult)
	}

	return strings.Join(values, ""), nil
}

func (u *UCI) AddListContext(ctx context.Context, path []string, value string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) != 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, unusable value", ErrInvalidInput)
	}

	query := utility.Query{
		Command:     "add_list",
		Keys:        append([]string{u.target}, path...),
		Value:       value,
		UseEquality: true,
	}

	_, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) DeleteListContext(ctx context.Context, path []string, value string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}
	if len(path) != 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%w, unusable value", ErrInvalidInput)
	}

	query := utility.Query{
		Command:     "del_list",
		Keys:        append([]string{u.target}, path...),
		Value:       value,
		UseEquality: true,
	}

	_, err := u.utility.ProcessContext(ctx, query)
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

	query := utility.Query{
		Command: "show",
		Keys:    append([]string{u.target}, path...),
	}

	lines, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return Poly{}, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	poly := toPoly(lines)
	if len(poly.sections) == 0 && len(poly.ctypes) == 0 {
		return Poly{}, fmt.Errorf("%w, no entries received", ErrEmptyResult)
	}

	return poly, nil
}

func (u *UCI) GetContext(ctx context.Context, path []string) ([]string, error) {
	if strings.TrimSpace(u.target) == "" {
		return nil, fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	if len(path) == 0 || len(path) > 2 {
		return nil, fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	query := utility.Query{
		Command:      "get",
		Keys:         append([]string{u.target}, path...),
		UseDelimeter: true,
	}

	lines, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	var values []string

	switch len(path) {
	case 1:
		stype := toType(lines)
		if stype == "" {
			return nil, fmt.Errorf("%w, no type received", ErrEmptyResult)
		}

		values = []string{stype}
	case 2:
		values = toValues(lines)
		if len(values) == 0 {
			return nil, fmt.Errorf("%w, no values received", ErrEmptyResult)
		}
	}

	return values, nil
}

func (u *UCI) SetContext(ctx context.Context, path []string, value string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	if len(path) == 0 || len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	query := utility.Query{
		Command:     "set",
		Keys:        append([]string{u.target}, path...),
		Value:       value,
		UseEquality: true,
	}

	_, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}

func (u *UCI) DeleteContext(ctx context.Context, path []string) error {
	if strings.TrimSpace(u.target) == "" {
		return fmt.Errorf("%w, unusable target", ErrInvalidInput)
	}

	if len(path) == 0 || len(path) > 2 {
		return fmt.Errorf("%w, unusable path", ErrInvalidInput)
	}

	query := utility.Query{
		Command: "delete",
		Keys:    append([]string{u.target}, path...),
	}

	_, err := u.utility.ProcessContext(ctx, query)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessingFailure, err)
	}

	return nil
}
