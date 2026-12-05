package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_06_020000_add_demo_flag", Run: addDemoFlag},
	{Name: "2026_12_06_010000_create_platform", Run: createPlatform},
	{Name: "2026_12_06_000000_create_providers_table", Run: createProvidersTable},
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
