package http

import (
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"log/slog"
	"net/http"
	"time"

	"github.com/aplulu/oidc-token-viewer/internal/usecase"
)

//go:embed templates/*.html
var templatesFS embed.FS

type Handler struct {
	authUsecase usecase.AuthUsecase
	log         *slog.Logger
	indexTmpl   *template.Template
	resultTmpl  *template.Template
}

func NewHandler(authUsecase usecase.AuthUsecase, log *slog.Logger) *Handler {
	indexTmpl := template.Must(template.New("layout").ParseFS(templatesFS, "templates/layout.html", "templates/index.html"))
	resultTmpl := template.Must(template.New("layout").ParseFS(templatesFS, "templates/layout.html", "templates/result.html"))

	return &Handler{
		authUsecase: authUsecase,
		log:         log,
		indexTmpl:   indexTmpl,
		resultTmpl:  resultTmpl,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.handleIndex)
	mux.HandleFunc("/login", h.handleLogin)
	mux.HandleFunc("/callback", h.handleCallback)
}

func (h *Handler) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if err := h.indexTmpl.ExecuteTemplate(w, "layout", nil); err != nil {
		h.log.Error("failed to execute index template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	state, err := generateRandomState()
	if err != nil {
		h.log.Error("failed to generate state", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Set state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Expires:  time.Now().Add(10 * time.Minute),
		HttpOnly: true,
		Path:     "/", // Important for callback to read it
	})

	url := h.authUsecase.GetLoginURL(state)
	http.Redirect(w, r, url, http.StatusFound)
}

func (h *Handler) handleCallback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	cookie, err := r.Cookie("oauth_state")
	if err != nil {
		h.log.Error("failed to get state cookie", "error", err)
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	if r.URL.Query().Get("state") != cookie.Value {
		h.log.Error("state mismatch")
		http.Error(w, "Invalid state", http.StatusBadRequest)
		return
	}

	// Exchange code
	code := r.URL.Query().Get("code")
	if code == "" {
		h.log.Error("code not found")
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	tokenResponse, err := h.authUsecase.ExchangeCode(r.Context(), code)
	if err != nil {
		h.log.Error("failed to exchange code", "error", err)
		http.Error(w, "Failed to exchange code: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		MaxAge:   -1,
		HttpOnly: true,
		Path:     "/",
	})

	// Render result
	// Marshal tokenResponse to JSON for the template to embed
	tokenJSON, err := json.Marshal(tokenResponse)
	if err != nil {
		h.log.Error("failed to marshal token response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := struct {
		TokenJSON template.JS
	}{
		TokenJSON: template.JS(tokenJSON),
	}

	if err := h.resultTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		h.log.Error("failed to execute result template", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func generateRandomState() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}