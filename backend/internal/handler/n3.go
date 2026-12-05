package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"group-platform/internal/repository"
	"group-platform/internal/service"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

func WithN3(next http.Handler, enabled bool, n service.N3, loggers ...*slog.Logger) http.Handler {
	if !enabled {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") || !strings.Contains(r.URL.Path, "synthetic") && !strings.Contains(r.URL.Path, "student-profiles") && !strings.Contains(r.URL.Path, "location-reports") && !strings.Contains(r.URL.Path, "student-volunteer-plans") && !strings.Contains(r.URL.Path, "student-volunteer-system") && !strings.Contains(r.URL.Path, "volunteer-overview") && !strings.Contains(r.URL.Path, "audit-events") && !strings.Contains(r.URL.Path, "student-interactions") && r.URL.Path != "/api/v1/account-auth-mode" {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		record := &n3StatusWriter{ResponseWriter: w}
		w = record
		defer func() {
			if len(loggers) > 0 && loggers[0] != nil {
				loggers[0].Info("request", "module", "http", "request_id", w.Header().Get("X-Request-ID"), "method", r.Method, "route", "n3-business", "status", record.status, "duration_ms", time.Since(started).Milliseconds())
			}
		}()
		if r.URL.RawQuery != "" && r.URL.Path != "/api/v1/teacher/audit-events" {
			n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			return
		}
		if r.URL.Path == "/api/v1/account-auth-mode" {
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				n3JSON(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil)
				return
			}
			n3JSON(w, http.StatusOK, "OK", map[string]string{"mode": "synthetic"})
			return
		}
		token := ""
		if c, e := r.Cookie("n3_session"); e == nil {
			token = c.Value
		}
		if r.URL.Path == "/api/v1/synthetic-sessions" {
			if r.Method != http.MethodPost {
				w.Header().Set("Allow", "POST")
				n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
				return
			}
			var in struct {
				Identity string `json:"identity"`
			}
			if !n3Decode(w, r, &in) || in.Identity != "n3-student-1" && in.Identity != "n3-student-2" && in.Identity != "n3-teacher-1" {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			b := make([]byte, 32)
			if _, e := rand.Read(b); e != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			token = hex.EncodeToString(b)
			if n.Session(r.Context(), in.Identity, token) != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "n3_session", Value: token, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 1800})
			n3JSON(w, 200, "OK", map[string]string{"identity": in.Identity, "label": "本地合成演示身份"})
			return
		}
		owner, role, e := n.Actor(r.Context(), token)
		if e != nil {
			http.SetCookie(w, &http.Cookie{Name: "n3_session", Value: "", Path: "/api/v1", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
			n3JSON(w, 401, "UNAUTHORIZED", nil)
			return
		}
		var allowed []string
		switch {
		case r.URL.Path == "/api/v1/synthetic-sessions/current":
			allowed = []string{http.MethodDelete}
		case r.URL.Path == "/api/v1/student-profiles":
			allowed = []string{http.MethodPost}
		case r.URL.Path == "/api/v1/student-profiles/me":
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/location-reports":
			allowed = []string{http.MethodPost}
		case r.URL.Path == "/api/v1/student-volunteer-plans/me":
			allowed = []string{http.MethodGet, http.MethodPut}
		case r.URL.Path == "/api/v1/student-volunteer-system/me":
			allowed = []string{http.MethodGet, http.MethodPost}
		case r.URL.Path == "/api/v1/location-reports/me":
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/student-interactions/information-search":
			allowed = []string{http.MethodPost}
		case strings.HasPrefix(r.URL.Path, "/api/v1/location-reports/"):
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/teacher/student-profiles":
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/teacher/student-volunteer-plans":
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/teacher/student-interactions":
			allowed = []string{http.MethodGet}
		case strings.HasPrefix(r.URL.Path, "/api/v1/teacher/student-interactions/"):
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/teacher/volunteer-overview":
			allowed = []string{http.MethodGet}
		case strings.HasPrefix(r.URL.Path, "/api/v1/teacher/volunteer-overview/"):
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/teacher/audit-events":
			allowed = []string{http.MethodGet}
		case strings.HasPrefix(r.URL.Path, "/api/v1/teacher/location-reports/"):
			allowed = []string{http.MethodGet}
		case r.URL.Path == "/api/v1/synthetic-accounts/me":
			allowed = []string{http.MethodDelete}
		}
		if len(allowed) > 0 && !slices.Contains(allowed, r.Method) {
			w.Header().Set("Allow", strings.Join(allowed, ", "))
			n3JSON(w, 405, "METHOD_NOT_ALLOWED", nil)
			return
		}
		if r.URL.Path == "/api/v1/synthetic-sessions/current" && r.Method == http.MethodDelete {
			if n.Revoke(r.Context(), token) != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: "n3_session", Value: "", Path: "/api/v1", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
			n3JSON(w, 200, "OK", nil)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/student-profiles" && r.Method == http.MethodPost:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if !n3IdempotencyKey.MatchString(key) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var p service.ProfileInput
			if !n3DecodeLimit(w, r, &p, 16*1024) || !p.Validate() {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			id, v, err := n.Profile(r.Context(), owner, key, p)
			if errors.Is(err, service.ErrIdempotencyConflict) {
				n3JSON(w, 409, "CONFLICT", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 201, "CREATED", map[string]any{"id": id, "version": v})
			}
		case r.URL.Path == "/api/v1/student-profiles/me" && r.Method == http.MethodGet:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			b, err := n.OwnProfile(r.Context(), owner)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", json.RawMessage(b))
			}
		case r.URL.Path == "/api/v1/location-reports" && r.Method == http.MethodPost:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if !n3IdempotencyKey.MatchString(key) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var empty struct{}
			if !n3Decode(w, r, &empty) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			id, v, err := n.Generate(r.Context(), owner, role, key)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 201, "CREATED", map[string]any{"id": id, "version": v})
			}
		case r.URL.Path == "/api/v1/student-volunteer-system/me" && (r.Method == http.MethodGet || r.Method == http.MethodPost):
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			if r.Method == http.MethodGet {
				doc, err := n.OwnVolunteerSimulation(r.Context(), owner)
				if err != nil {
					n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				} else {
					n3JSON(w, 200, "OK", doc)
				}
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if !n3IdempotencyKey.MatchString(key) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var action service.VolunteerSimulationAction
			if !n3DecodeLimit(w, r, &action, 64*1024) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			doc, err := n.ApplyVolunteerSimulationAction(r.Context(), owner, key, action)
			var conflict service.VolunteerSimulationConflictError
			if errors.As(err, &conflict) {
				n3JSON(w, 409, "CONFLICT", map[string]string{"reason": conflict.Code, "message": conflict.Message, "unlock_at": conflict.UnlockAt})
			} else if errors.Is(err, service.ErrIdempotencyConflict) {
				n3JSON(w, 409, "CONFLICT", map[string]string{"reason": "idempotency_conflict"})
			} else if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil && (strings.Contains(err.Error(), "invalid") || strings.Contains(err.Error(), "unknown") || strings.Contains(err.Error(), "bounds")) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", doc)
			}
		case r.URL.Path == "/api/v1/student-volunteer-plans/me" && (r.Method == http.MethodGet || r.Method == http.MethodPut):
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			if r.Method == http.MethodGet {
				body, err := n.OwnVolunteerPlan(r.Context(), owner)
				if errors.Is(err, service.ErrN3NotFound) {
					n3JSON(w, 404, "NOT_FOUND", nil)
				} else if err != nil {
					n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				} else {
					n3JSON(w, 200, "OK", json.RawMessage(body))
				}
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if !n3IdempotencyKey.MatchString(key) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var plan service.VolunteerPlanInput
			if !n3DecodeLimit(w, r, &plan, 16*1024) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			if len(plan.Choices) > 3 {
				n3JSON(w, 409, "CONFLICT", map[string]any{"limit": 3})
				return
			}
			if !plan.Validate() {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			id, version, err := n.SaveVolunteerPlan(r.Context(), owner, key, plan)
			var locked repository.VolunteerPlanLockedError
			if errors.As(err, &locked) {
				n3JSON(w, 409, "CONFLICT", map[string]any{"lock_until": locked.Until.UTC().Format(time.RFC3339)})
			} else if errors.Is(err, service.ErrIdempotencyConflict) {
				n3JSON(w, 409, "CONFLICT", nil)
			} else if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 201, "CREATED", map[string]any{"id": id, "version": version})
			}
		case r.URL.Path == "/api/v1/student-interactions/information-search" && r.Method == http.MethodPost:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if !n3IdempotencyKey.MatchString(key) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			var input struct {
				ResultCount *int `json:"result_count"`
			}
			if !n3Decode(w, r, &input) || input.ResultCount == nil || *input.ResultCount < 0 || *input.ResultCount > 20 {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			if err := n.RecordInformationSearch(r.Context(), owner, key, *input.ResultCount); errors.Is(err, service.ErrIdempotencyConflict) {
				n3JSON(w, 409, "CONFLICT", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 201, "CREATED", map[string]bool{"recorded": true})
			}
		case r.URL.Path == "/api/v1/location-reports/me" && r.Method == http.MethodGet:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			body, err := n.LatestOwnReport(r.Context(), owner)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", json.RawMessage(body))
			}
		case strings.HasPrefix(r.URL.Path, "/api/v1/location-reports/") && r.Method == http.MethodGet:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/location-reports/")
			b, err := n.OwnReport(r.Context(), owner, id)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", json.RawMessage(b))
			}
		case r.URL.Path == "/api/v1/teacher/student-profiles" && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			items, err := n.TeacherProfiles(r.Context())
			if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				out := make([]json.RawMessage, 0, len(items))
				for _, item := range items {
					out = append(out, json.RawMessage(item))
				}
				n3JSON(w, 200, "OK", out)
			}
		case r.URL.Path == "/api/v1/teacher/student-volunteer-plans" && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			items, err := n.TeacherVolunteerPlans(r.Context())
			if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			out := make([]json.RawMessage, 0, len(items))
			for _, item := range items {
				out = append(out, json.RawMessage(item))
			}
			n3JSON(w, 200, "OK", out)
		case r.URL.Path == "/api/v1/teacher/student-interactions" && r.Method == http.MethodGet || strings.HasPrefix(r.URL.Path, "/api/v1/teacher/student-interactions/") && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			studentID := strings.TrimPrefix(r.URL.Path, "/api/v1/teacher/student-interactions/")
			if r.URL.Path == "/api/v1/teacher/student-interactions" {
				studentID = ""
			} else if !n3AccountID.MatchString(studentID) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			items, err := n.TeacherInteractions(r.Context(), studentID)
			if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			out := make([]json.RawMessage, 0, len(items))
			for _, item := range items {
				out = append(out, json.RawMessage(item))
			}
			n3JSON(w, 200, "OK", out)
		case r.URL.Path == "/api/v1/teacher/volunteer-overview" && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			overview, err := n.TeacherVolunteerOverview(r.Context())
			if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, 200, "OK", overview)
		case strings.HasPrefix(r.URL.Path, "/api/v1/teacher/volunteer-overview/") && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			studentID := strings.TrimPrefix(r.URL.Path, "/api/v1/teacher/volunteer-overview/")
			if !n3AccountID.MatchString(studentID) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			row, err := n.TeacherVolunteerDetail(r.Context(), studentID)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", row)
			}
		case r.URL.Path == "/api/v1/teacher/audit-events" && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			limit := 100
			if raw := r.URL.Query().Get("limit"); raw != "" {
				parsed, convErr := strconv.Atoi(raw)
				if convErr != nil {
					n3JSON(w, 400, "INVALID_ARGUMENT", nil)
					return
				}
				limit = parsed
			}
			rows, err := n.TeacherAuditEvents(r.Context(), repository.AuditFilter{
				Actor:  r.URL.Query().Get("actor"),
				Result: r.URL.Query().Get("result"),
				Target: r.URL.Query().Get("target"),
			}, limit)
			if errors.Is(err, service.ErrAuditInvalidFilter) {
				n3JSON(w, 400, "INVALID_ARGUMENT", nil)
				return
			}
			if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
				return
			}
			n3JSON(w, 200, "OK", map[string]any{"events": rows, "limit": limit})
		case strings.HasPrefix(r.URL.Path, "/api/v1/teacher/location-reports/") && r.Method == http.MethodGet:
			if role != "teacher" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/teacher/location-reports/")
			a, b, err := n.TeacherReport(r.Context(), id)
			if errors.Is(err, service.ErrN3NotFound) {
				n3JSON(w, 404, "NOT_FOUND", nil)
			} else if err != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				n3JSON(w, 200, "OK", map[string]json.RawMessage{"report": a, "evidence": b})
			}
		case r.URL.Path == "/api/v1/synthetic-accounts/me" && r.Method == http.MethodDelete:
			if role != "student" {
				n3JSON(w, 403, "FORBIDDEN", nil)
				return
			}
			if n.Delete(r.Context(), owner) != nil {
				n3JSON(w, 503, "DEPENDENCY_UNAVAILABLE", nil)
			} else {
				http.SetCookie(w, &http.Cookie{Name: "n3_session", Value: "", Path: "/api/v1", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteStrictMode})
				n3JSON(w, 200, "OK", nil)
			}
		default:
			n3JSON(w, 401, "UNAUTHORIZED", nil)
		}
	})
}

type n3StatusWriter struct {
	http.ResponseWriter
	status int
}

func (w *n3StatusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

// Flush lets streaming handlers push events through the status wrapper.
func (w *n3StatusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *n3StatusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func n3Decode(w http.ResponseWriter, r *http.Request, v any) bool {
	return n3DecodeLimit(w, r, v, 4096)
}
func n3DecodeLimit(w http.ResponseWriter, r *http.Request, v any, limit int64) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return false
	}
	var extra any
	return d.Decode(&extra) == io.EOF
}
func n3JSON(w http.ResponseWriter, status int, code string, data any) {
	idb := make([]byte, 16)
	_, _ = rand.Read(idb)
	id := hex.EncodeToString(idb)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Request-ID", id)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Code: code, Message: code, Data: data, RequestID: id})
}

var n3IdempotencyKey = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var n3AccountID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,36}$`)
