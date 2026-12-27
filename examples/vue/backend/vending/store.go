// Package vending implements the in-memory Mini Vending business logic for
// the Vue 3 + Go example. No database: users, sessions, stock, balances and
// activity logs live only in this process and reset on restart.
package vending

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/FachengG/ai18n/examples/vue/backend/i18n"
)

const (
	DemoUsername = "demo"
	DemoPassword = "vending123"
	maxLogs      = 50
)

var coinValues = map[int]bool{25: true, 50: true, 100: true, 500: true}

type productDef struct {
	id, code   string
	nameKey    i18n.MessageKey
	priceCents int
	stock      int
}

var productDefs = []productDef{
	{"a1", "A1", i18n.EN_55Jj_product_cola, 150, 3},
	{"a2", "A2", i18n.EN_7ra4_product_water, 100, 5},
	{"a3", "A3", i18n.EN_3FjP_product_coffee, 200, 2},
	{"a4", "A4", i18n.EN_jD7P_product_chips, 125, 1},
	{"b1", "B1", i18n.EN_3R3j_product_candy, 75, 0},
}

// AppError is a localized API error (HTTP status + generated catalog message key/params).
type AppError struct {
	Status int
	Key    i18n.MessageKey
	Params map[string]string
}

func (e *AppError) Error() string { return i18n.M(e.Key) }

type logEvent struct {
	level  string
	key    i18n.MessageKey
	params map[string]any
	time   string
}

type session struct {
	username     string
	balanceCents int
	coinCount    int
	logs         []logEvent
}

// Store is the in-memory vending machine state.
type Store struct {
	mu       sync.Mutex
	users    map[string]string
	sessions map[string]*session
	products []productDef
}

// NewStore creates a fresh in-memory store.
func NewStore() *Store {
	products := make([]productDef, len(productDefs))
	copy(products, productDefs)
	return &Store{
		users:    map[string]string{DemoUsername: DemoPassword},
		sessions: map[string]*session{},
		products: products,
	}
}

// Product is the public API view of a product row.
type Product struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
	Stock      int    `json:"stock"`
}

// LogEntry is one localized activity-log line.
type LogEntry struct {
	Level   string `json:"level"`
	Message string `json:"message"`
	Time    string `json:"time"`
}

// State is the machine snapshot returned by GET /api/machine and mutations.
type State struct {
	Locale       string     `json:"locale"`
	BalanceCents int        `json:"balance_cents"`
	CoinCount    int        `json:"coin_count"`
	Products     []Product  `json:"products"`
	Logs         []LogEntry `json:"logs"`
	Message      string     `json:"message,omitempty"`
}

type LoginResponse struct {
	Token   string            `json:"token"`
	User    map[string]string `json:"user"`
	Message string            `json:"message"`
}

func formatMoney(cents int) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func (s *Store) product(id string) *productDef {
	for i := range s.products {
		if s.products[i].id == id {
			return &s.products[i]
		}
	}
	return nil
}

func (s *Store) productName(locale string, product *productDef) string {
	return i18n.TranslateMessage(locale, product.nameKey, nil)
}

func (s *Store) addLog(sess *session, level string, key i18n.MessageKey, params map[string]any) {
	if params != nil {
		copied := make(map[string]any, len(params))
		for k, v := range params {
			copied[k] = v
		}
		params = copied
	}
	sess.logs = append(sess.logs, logEvent{level: level, key: key, params: params, time: time.Now().UTC().Format(time.RFC3339)})
	if len(sess.logs) > maxLogs {
		sess.logs = sess.logs[len(sess.logs)-maxLogs:]
	}
}

func renderParams(locale string, params map[string]any) map[string]string {
	if len(params) == 0 {
		return nil
	}
	out := make(map[string]string, len(params))
	for k, v := range params {
		if key, ok := v.(i18n.MessageKey); ok {
			out[k] = i18n.TranslateMessage(locale, key, nil)
		} else {
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}

func (s *Store) stateLocked(sess *session, locale string) State {
	state := State{
		Locale:       i18n.Normalize(locale),
		BalanceCents: sess.balanceCents,
		CoinCount:    sess.coinCount,
		Products:     make([]Product, 0, len(s.products)),
		Logs:         make([]LogEntry, 0, len(sess.logs)),
	}
	for i := range s.products {
		p := &s.products[i]
		state.Products = append(state.Products, Product{
			ID: p.id, Code: p.code, Name: s.productName(locale, p), PriceCents: p.priceCents, Stock: p.stock,
		})
	}
	for i := len(sess.logs) - 1; i >= 0; i-- {
		event := sess.logs[i]
		state.Logs = append(state.Logs, LogEntry{
			Level:   event.level,
			Message: i18n.TranslateMessage(locale, event.key, renderParams(locale, event.params)),
			Time:    event.time,
		})
	}
	return state
}

func (s *Store) actionLocked(sess *session, locale string, messageKey i18n.MessageKey, params map[string]string) State {
	state := s.stateLocked(sess, locale)
	state.Message = i18n.TranslateMessage(locale, messageKey, params)
	return state
}

func (s *Store) sessionLocked(token string) (*session, error) {
	sess := s.sessions[token]
	if sess == nil {
		return nil, &AppError{Status: 401, Key: i18n.EN_yF4j_error_notsignedin}
	}
	return sess, nil
}

func newToken() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

// Health returns the localized health payload.
func (s *Store) Health(locale string) map[string]string {
	return map[string]string{"status": "ok", "message": i18n.TranslateMessage(locale, i18n.EN_3re4_health_ok, nil)}
}

// Login authenticates the demo user and creates an in-memory session.
func (s *Store) Login(username, password, locale string) (LoginResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	username = strings.TrimSpace(username)
	if username == "" {
		return LoginResponse{}, &AppError{Status: 400, Key: i18n.EN_Dej4_login_usernamerequired}
	}
	if strings.TrimSpace(password) == "" {
		return LoginResponse{}, &AppError{Status: 400, Key: i18n.EN_y5TP_login_passwordrequired}
	}
	if s.users[username] != password {
		return LoginResponse{}, &AppError{Status: 401, Key: i18n.EN_hyRP_login_invalid}
	}
	token := newToken()
	sess := &session{username: username}
	s.sessions[token] = sess
	s.addLog(sess, "info", i18n.EN_r3yj_log_signedin, map[string]any{"name": username})
	return LoginResponse{
		Token:   token,
		User:    map[string]string{"username": username},
		Message: i18n.TranslateMessage(locale, i18n.EN_jjnj_login_success, map[string]string{"name": username}),
	}, nil
}

// Logout invalidates the session.
func (s *Store) Logout(token, locale string) (map[string]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return nil, err
	}
	s.addLog(sess, "info", i18n.EN_HRJj_log_signedout, nil)
	delete(s.sessions, token)
	return map[string]string{"message": i18n.TranslateMessage(locale, i18n.EN_f7tj_action_loggedout, nil)}, nil
}

// Machine returns the current localized machine state.
func (s *Store) Machine(token, locale string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return State{}, err
	}
	return s.stateLocked(sess, locale), nil
}

// InsertCoin validates and inserts a coin value (cents).
func (s *Store) InsertCoin(token string, amountCents *int, locale string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return State{}, err
	}
	if amountCents == nil || !coinValues[*amountCents] {
		display := "?"
		if amountCents != nil {
			display = formatMoney(*amountCents)
		}
		s.addLog(sess, "warn", i18n.EN_Je7P_log_unsupportedcoin, map[string]any{"amount": display})
		return State{}, &AppError{Status: 400, Key: i18n.EN_fj5j_error_unsupportedcoin}
	}
	amount := *amountCents
	sess.balanceCents += amount
	sess.coinCount++
	display := formatMoney(amount)
	s.addLog(sess, "info", i18n.EN_75ej_log_coininserted, map[string]any{"amount": display})
	return s.actionLocked(sess, locale, i18n.EN_Frfj_action_coinsinserted, map[string]string{"amount": display}), nil
}

// Purchase dispenses a product when stock and balance permit.
func (s *Store) Purchase(token, productID, locale string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return State{}, err
	}
	product := s.product(productID)
	if product == nil {
		s.addLog(sess, "warn", i18n.EN_DH3P_log_productnotfound, map[string]any{"product": productID})
		return State{}, &AppError{Status: 404, Key: i18n.EN_yeF4_error_productnotfound}
	}
	name := s.productName(locale, product)
	if product.stock <= 0 {
		s.addLog(sess, "warn", i18n.EN_3rPj_log_outofstock, map[string]any{"product": product.nameKey})
		return State{}, &AppError{Status: 409, Key: i18n.EN_D5DP_error_outofstock, Params: map[string]string{"product": name}}
	}
	if sess.balanceCents < product.priceCents {
		s.addLog(sess, "warn", i18n.EN_JFa4_log_insufficientbalance, map[string]any{"product": product.nameKey})
		return State{}, &AppError{Status: 400, Key: i18n.EN_ayRP_error_insufficientbalance}
	}
	sess.balanceCents -= product.priceCents
	product.stock--
	amount := formatMoney(product.priceCents)
	s.addLog(sess, "info", i18n.EN_jr74_log_dispensed, map[string]any{"product": product.nameKey, "amount": amount})
	if product.stock == 0 {
		s.addLog(sess, "warn", i18n.EN_3rPj_log_outofstock, map[string]any{"product": product.nameKey})
	}
	return s.actionLocked(sess, locale, i18n.EN_nFy4_action_dispensed, map[string]string{"product": name}), nil
}

// Refund returns the remaining credit.
func (s *Store) Refund(token, locale string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return State{}, err
	}
	if sess.balanceCents <= 0 {
		return State{}, &AppError{Status: 400, Key: i18n.EN_Pe3j_error_nocredit}
	}
	amount := formatMoney(sess.balanceCents)
	sess.balanceCents = 0
	sess.coinCount = 0
	s.addLog(sess, "info", i18n.EN_RFfP_log_refunded, map[string]any{"amount": amount})
	return s.actionLocked(sess, locale, i18n.EN_neaP_action_refunded, map[string]string{"amount": amount}), nil
}

// Restock adds three units to every product.
func (s *Store) Restock(token, locale string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, err := s.sessionLocked(token)
	if err != nil {
		return State{}, err
	}
	for i := range s.products {
		s.products[i].stock += 3
	}
	s.addLog(sess, "info", i18n.EN_aD3P_log_restocked, nil)
	return s.actionLocked(sess, locale, i18n.EN_PH7P_action_restocked, nil), nil
}

// CatalogPayload returns the locale catalogs served to the frontend.
func CatalogPayload() map[string]any {
	return map[string]any{"source_locale": i18n.SourceLocale(), "locales": i18n.Catalogs()}
}
