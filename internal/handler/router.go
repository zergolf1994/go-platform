package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/zergolf1994/go-platform/internal/config"
	"github.com/zergolf1994/go-platform/internal/service"
	"github.com/zergolf1994/go-platform/pkg/response"
)

// NewRouter creates the main HTTP router with all routes
func NewRouter(svc *service.Services, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	// ─── Global Middleware ────────────────────────────────────────
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Timeout(30 * time.Second))

	// ─── CORS ────────────────────────────────────────────────────
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.PublicURL, cfg.AccountURL, cfg.PanelURL, cfg.AdminURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// ─── Health Check ────────────────────────────────────────────
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.OK(w, map[string]string{"status": "ok", "version": "1.0.0"})
	})

	// ─── API v1 ──────────────────────────────────────────────────
	r.Route("/api/v1", func(r chi.Router) {

		// Auth (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", notImpl)
			r.Post("/login", notImpl)
			r.Post("/logout", notImpl)
			r.Post("/email/verify", notImpl)
			r.Post("/password/reset", notImpl)
			r.Post("/password/set", notImpl)
			r.Get("/oauth/{provider}", notImpl)
			r.Get("/oauth/{provider}/callback", notImpl)
			r.Post("/2fa/verify", notImpl)
			r.Post("/magic-link/send", notImpl)
			r.Post("/magic-link/verify", notImpl)
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			// TODO: r.Use(middleware.Auth)

			// User
			r.Route("/users", func(r chi.Router) {
				r.Get("/me", notImpl)
				r.Patch("/me", notImpl)
				r.Delete("/me", notImpl)
				r.Put("/me/metadata", notImpl)
				r.Get("/me/sessions", notImpl)
				r.Delete("/me/sessions/{sessionId}", notImpl)
			})

			// Workspaces
			r.Route("/workspaces", func(r chi.Router) {
				r.Get("/", notImpl)
				r.Post("/", notImpl)

				r.Route("/{spaceSlug}", func(r chi.Router) {
					r.Get("/", notImpl)
					r.Patch("/name", notImpl)
					r.Patch("/slug", notImpl)
					r.Patch("/avatar", notImpl)
					r.Patch("/settings", notImpl)
					r.Delete("/", notImpl)
					r.Post("/restore", notImpl)
					r.Post("/transfer", notImpl)

					// Files
					r.Route("/files", func(r chi.Router) {
						r.Get("/", notImpl)
						r.Post("/", notImpl)
						r.Get("/{fileSlug}", notImpl)
						r.Patch("/{fileId}/rename", notImpl)
						r.Patch("/{fileId}/move", notImpl)
						r.Post("/{fileId}/clone", notImpl)
						r.Post("/{fileId}/trash", notImpl)
						r.Post("/{fileId}/recover", notImpl)
						r.Delete("/{fileId}", notImpl)
						r.Post("/{fileId}/star", notImpl)
						r.Get("/{fileId}/breadcrumb", notImpl)
					})

					// Folders
					r.Route("/folders", func(r chi.Router) {
						r.Post("/", notImpl)
						r.Get("/browse", notImpl)
					})
					r.Get("/tree", notImpl)

					// Members
					r.Route("/members", func(r chi.Router) {
						r.Get("/", notImpl)
						r.Post("/invite", notImpl)
						r.Patch("/{memberId}", notImpl)
						r.Post("/join", notImpl)
						r.Post("/leave", notImpl)
					})

					// Domains
					r.Route("/domains", func(r chi.Router) { r.Get("/", notImpl); r.Post("/", notImpl) })

					// Adverts
					r.Route("/adverts", func(r chi.Router) { r.Get("/", notImpl); r.Post("/", notImpl) })

					// API Keys
					r.Route("/api-keys", func(r chi.Router) { r.Get("/", notImpl); r.Post("/", notImpl) })

					// Subscription
					r.Get("/upgrade", notImpl)
					r.Post("/upgrade", notImpl)

					// Stats
					r.Get("/stats", notImpl)
					r.Get("/stats/uploads", notImpl)
					r.Get("/activities", notImpl)
				})
			})

			// Shared resource routes
			r.Route("/domains", func(r chi.Router) {
				r.Get("/{domainId}", notImpl)
				r.Delete("/{domainId}", notImpl)
				r.Patch("/{domainId}/player", notImpl)
				r.Patch("/{domainId}/ads", notImpl)
			})
			r.Route("/adverts", func(r chi.Router) { r.Patch("/{advertId}", notImpl); r.Delete("/{advertId}", notImpl) })
			r.Delete("/api-keys/{keyId}", notImpl)

			// Invoices
			r.Route("/invoices", func(r chi.Router) {
				r.Get("/", notImpl)
				r.Get("/{invoiceId}", notImpl)
				r.Post("/{invoiceId}/cancel", notImpl)
			})

			// Admin
			r.Route("/admin", func(r chi.Router) {
				// TODO: r.Use(middleware.RequireAdmin)
				r.Get("/stats", notImpl)
				r.Get("/users", notImpl)
				r.Get("/workspaces", notImpl)
				r.Get("/files", notImpl)
				r.Get("/medias", notImpl)
				r.Get("/invoices", notImpl)
				r.Get("/domains", notImpl)
				r.Get("/adverts", notImpl)
				r.Get("/api-keys", notImpl)
				r.Get("/oauths", notImpl)

				r.Route("/storages", func(r chi.Router) {
					r.Get("/", notImpl)
					r.Post("/", notImpl)
					r.Patch("/{storageId}", notImpl)
					r.Delete("/{storageId}", notImpl)
					r.Post("/health-check", notImpl)
					r.Get("/{storageId}/scripts", notImpl)
					r.Post("/{storageId}/migrate", notImpl)
				})

				r.Patch("/workspaces/{workspaceId}", notImpl)
				r.Post("/users/{userId}/magic-link", notImpl)
				r.Put("/settings", notImpl)
				r.Get("/invoices/{invoiceId}/renew-preview", notImpl)
				r.Post("/invoices/{invoiceId}/renew", notImpl)
			})
		})
	})

	return r
}

func notImpl(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusNotImplemented, response.APIResponse{
		Success: false,
		Error:   &response.APIError{Code: "NOT_IMPLEMENTED", Message: "This endpoint is not yet implemented"},
	})
}
