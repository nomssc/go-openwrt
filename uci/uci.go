//                           _
//   ___ ____  ______ ______(_)
//  / _ `/ _ \/___/ // / __/ /
//  \_, /\___/    \_,_/\__/_/
// /___/
//

package uci

import (
	"context"
	"fmt"
	"github.com/nomssc/go-openwrt/internal/connection"
	"github.com/nomssc/go-openwrt/internal/validation"
	"github.com/nomssc/go-openwrt/uci/internal/conversion"
	"github.com/nomssc/go-openwrt/uci/internal/helpers"
	"github.com/nomssc/go-openwrt/uci/internal/models"
	"github.com/nomssc/go-openwrt/uci/internal/run"
	"strings"
)

type Runner interface {
	RunContext(ctx context.Context, command string, arguments ...string) (string, error)
}

type Connector interface {
	Credentials() ([]string, error)
	BuildRemote(arguments ...string) ([]string, error)
	Sanitize(value string) (string, error)
	Delimit() string
}

type ConnectionDefault struct {
	c *connection.ConnectionDefault
}

func NewConnectionDefault() *ConnectionDefault {
	return &ConnectionDefault{c: connection.NewConnectionDefault()}
}

func (c *ConnectionDefault) Credentials() ([]string, error) {
	return c.c.Credentials()
}

func (c *ConnectionDefault) BuildRemote(arguments ...string) ([]string, error) {
	return c.c.BuildRemote(arguments...)
}

func (c *ConnectionDefault) Sanitize(value string) (string, error) {
	return c.c.Sanitize(value)
}

func (c *ConnectionDefault) Delimit() string {
	return c.c.Delimit()
}

type ConnectionSSH struct {
	c *connection.ConnectionSSH
}

func NewConnectionSSH(user, address string, port int, key string) *ConnectionSSH {
	return &ConnectionSSH{c: connection.NewConnectionSSH(user, address, port, key)}
}

func (c *ConnectionSSH) Credentials() ([]string, error) {
	return c.c.Credentials()
}

func (c *ConnectionSSH) BuildRemote(arguments ...string) ([]string, error) {
	return c.c.BuildRemote(arguments...)
}

func (c *ConnectionSSH) Sanitize(value string) (string, error) {
	return c.c.Sanitize(value)
}

func (c *ConnectionSSH) Delimit() string {
	return c.c.Delimit()
}

type Converter interface {
	ToPoly(raw string) (*models.Poly, error)
	ToType(raw string) ([]string, error)
	ToValues(raw string) ([]string, error)
}

type Option struct {
	o *models.Option
}

func (o *Option) Name() string {
	return o.o.Name()
}

func (o *Option) Count() int {
	return o.o.Count()
}

type Component struct {
	c *models.Component
}

func (c *Component) Name() string {
	return c.c.Name()
}

func (c *Component) Count() int {
	return c.c.Count()
}

func (c *Component) Options() []Option {
	models := c.c.Options()

	ops := make([]Option, len(models))

	for i, model := range models {
		ops[i] = Option{&model}
	}

	return ops
}

type Poly struct {
	p *models.Poly
}

func (p *Poly) All() ([]Component, bool) {
	models, ok := p.p.All()
	if !ok {
		return nil, false
	}

	cs := make([]Component, len(models))

	for i, model := range models {
		cs[i] = Component{&model}
	}

	return cs, true
}

func (p *Poly) View(component string) (Component, bool) {
	model, ok := p.p.View(component)
	if !ok {
		return Component{}, false
	}

	return Component{&model}, true
}

func (p *Poly) OfKind(ctype string) ([]Component, bool) {
	models, ok := p.p.OfKind(ctype)
	if !ok {
		return nil, false
	}

	cs := make([]Component, len(models))

	for i, model := range models {
		cs[i] = Component{&model}
	}

	return cs, true
}

type Config struct {
	CommitAutomatically bool
	TrustFiles          bool
}

type UCI struct {
	run        Runner
	connection Connector
	conversion Converter

	autocommit bool

	binary string
	target string
}

func New(target string, conn Connector, c Config) *UCI {
	if conn == nil {
		panic(ErrInvalidConnection)
	}

	switch c := conn.(type) {
	case *ConnectionDefault:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	case *ConnectionSSH:
		if c == nil {
			panic(ErrInvalidConnection)
		}
	default:
		panic(ErrInvalidConnection)
	}

	switch {

	case !helpers.IsValidPath([]string{target}):
		panic(ErrInvalidTarget)
	}

	uci := &UCI{
		run:        run.New(),
		connection: conn,
		conversion: conversion.New(c.TrustFiles),

		autocommit: c.CommitAutomatically,

		binary: "uci",
		target: target,
	}

	return uci
}

func (u *UCI) CommitContext(ctx context.Context) error {
	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"commit",
		u.target,
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (u *UCI) RevertContext(ctx context.Context) error {
	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"revert",
		u.target,
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	return nil
}

func (u *UCI) AddContext(ctx context.Context, ctype string) (string, error) {
	if !validation.IsAlphanumericWord(ctype) {
		return "", ErrForbidType
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return "", fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"add",
		u.target,
		ctype,
	)
	if err != nil {
		return "", fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	raw, err := u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return "", fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	v, err := u.conversion.ToValues(raw)
	if err != nil {
		return "", fmt.Errorf("%w. %w", ErrFailedConverting, err)
	}
	if len(v) == 0 {
		return "", ErrFailedConverting
	}

	if u.autocommit {
		err := u.CommitContext(ctx)
		if err != nil {
			return "", fmt.Errorf("%w. %w", ErrFailedRunning, err)
		}
	}

	return v[0], nil
}

func (u *UCI) AddListContext(ctx context.Context, component, option string, value string) error {
	path := []string{u.target, component, option}

	if !helpers.IsValidPath(path) {
		return ErrForbidPath
	}
	if strings.TrimSpace(value) == "" {
		return ErrForbidValue
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	value, err = u.connection.Sanitize(value)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"add_list",
		fmt.Sprintf("%s=%s", strings.Join(path, "."), value),
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	if u.autocommit {
		err := u.CommitContext(ctx)
		if err != nil {
			return fmt.Errorf("%w. %w", ErrFailedRunning, err)
		}
	}

	return nil
}

func (u *UCI) DeleteListContext(ctx context.Context, component, option string, value string) error {
	path := []string{u.target, component, option}

	if !helpers.IsValidPath(path) {
		return ErrForbidPath
	}
	if strings.TrimSpace(value) == "" {
		return ErrForbidValue
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	value, err = u.connection.Sanitize(value)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"del_list",
		fmt.Sprintf("%s=%s", strings.Join(path, "."), value),
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	if u.autocommit {
		err := u.CommitContext(ctx)
		if err != nil {
			return fmt.Errorf("%w. %w", ErrFailedRunning, err)
		}
	}

	return nil
}

func (u *UCI) ShowContext(ctx context.Context) (*Poly, error) {
	c, err := u.connection.Credentials()
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"show",
		u.target,
	)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	raw, err := u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	p, err := u.conversion.ToPoly(raw)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConverting, err)
	}

	return &Poly{p: p}, nil
}

func (u *UCI) GetContext(ctx context.Context, component, option string) ([]string, error) {
	path := []string{u.target, component, option}

	if !helpers.IsValidPath(path) {
		return nil, ErrForbidPath
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"-d", u.connection.Delimit(),
		"get",
		strings.Join(path, "."),
	)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	raw, err := u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	v, err := u.conversion.ToValues(raw)
	if err != nil {
		return nil, fmt.Errorf("%w. %w", ErrFailedConverting, err)
	}

	return v, nil
}

func (u *UCI) SetContext(ctx context.Context, component, option string, value string) error {
	path := []string{u.target, component, option}

	if !helpers.IsValidPath(path) {
		return ErrForbidPath
	}
	if strings.TrimSpace(value) == "" {
		return ErrForbidValue
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	value, err = u.connection.Sanitize(value)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"set",
		fmt.Sprintf("%s=%s", strings.Join(path, "."), value),
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	if u.autocommit {
		err := u.CommitContext(ctx)
		if err != nil {
			return fmt.Errorf("%w. %w", ErrFailedRunning, err)
		}
	}

	return nil
}

func (u *UCI) DeleteContext(ctx context.Context, component, option string) error {
	path := []string{u.target, component, option}

	if !helpers.IsValidPath(path) {
		return ErrForbidPath
	}

	c, err := u.connection.Credentials()
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}
	r, err := u.connection.BuildRemote(
		u.binary,
		"delete",
		strings.Join(path, "."),
	)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedConnecting, err)
	}

	query := make([]string, 0, len(c)+len(r))
	query = append(query, c...)
	query = append(query, r...)

	_, err = u.run.RunContext(ctx, query[0], query[1:]...)
	if err != nil {
		return fmt.Errorf("%w. %w", ErrFailedRunning, err)
	}

	if u.autocommit {
		err := u.CommitContext(ctx)
		if err != nil {
			return fmt.Errorf("%w. %w", ErrFailedRunning, err)
		}
	}

	return nil
}
