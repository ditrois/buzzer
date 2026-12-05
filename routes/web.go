package routes

import (
	"app/handlers/accounts"
	"app/handlers/admin"
	"app/handlers/campaigns"
	"app/handlers/campaignstatus"
	"app/handlers/claims"
	"app/handlers/dashboard"
	"app/handlers/deposits"
	"app/handlers/evidence"
	"app/handlers/home"
	"app/handlers/memberships"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/reports"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/submissions"
	"app/handlers/wallet"
	"app/handlers/withdrawals"
	appmiddleware "app/middleware"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"net/http"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show).Name("home")
	route.Get("/campaigns", campaigns.Index)
	route.Get("/campaigns/{campaign}", campaigns.Show)
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("login"))
		route.Get("/register", registrations.Create)
		route.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("register"))
		route.Get("/forgot-password", passwords.Create)
		route.Post("/forgot-password", passwords.Store).Middleware(middleware.ThrottlePerMinute(3).WithBucket("password"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Middleware(middleware.ThrottlePerMinute(10).WithBucket("reset"))
	})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy)
		route.Get("/wallet", wallet.Index)
		route.Get("/evidence/{evidence}", evidence.Show)
		route.Get("/campaigns/{campaign}/report", reports.Show)
		route.Post("/campaigns/{campaign}/status", campaignstatus.Store)
		route.Middleware(appmiddleware.Role("brand")).Group(func(route *routing.Router) {
			route.Get("/campaigns/create", campaigns.Create)
			route.Post("/campaigns", campaigns.Store)
			route.Get("/campaigns/{campaign}/edit", campaigns.Edit)
			route.Post("/campaigns/{campaign}/edit", campaigns.Update)
			route.Post("/deposits", deposits.Store).Limits(web.Limits{Uploads: 12 << 20}).Middleware(middleware.ThrottlePerMinute(6).WithBucket("proof-uploads"))
		})
		route.Middleware(appmiddleware.Role("creator")).Group(func(route *routing.Router) {
			route.Get("/accounts", accounts.Index)
			route.Post("/accounts", accounts.Store).Limits(web.Limits{Uploads: 52 << 20}).Middleware(middleware.ThrottlePerMinute(6).WithBucket("proof-uploads"))
			route.Post("/accounts/{account}/resubmit", accounts.Update).Limits(web.Limits{Uploads: 52 << 20}).Middleware(middleware.ThrottlePerMinute(6).WithBucket("proof-uploads"))
			route.Post("/campaigns/{campaign}/join", memberships.Store)
			route.Get("/submissions", submissions.Index)
			route.Post("/submissions", submissions.Store).Limits(web.Limits{Uploads: 52 << 20}).Middleware(middleware.ThrottlePerMinute(6).WithBucket("proof-uploads"))
			route.Post("/submissions/{submission}/claims", claims.Store).Limits(web.Limits{Uploads: 52 << 20}).Middleware(middleware.ThrottlePerMinute(6).WithBucket("proof-uploads"))
			route.Post("/withdrawals", withdrawals.Store).Middleware(middleware.ThrottlePerMinute(5).WithBucket("withdrawals"))
		})
		route.Middleware(appmiddleware.Role("admin")).Group(func(route *routing.Router) {
			route.Get("/admin", admin.Index)
			route.Post("/admin/reviews", admin.Store)
			route.Post("/admin/settings", settings.Store)
		})
	})
	route.Fallback(func(*web.Request) *web.Response { return web.Abort(http.StatusNotFound) })
}
