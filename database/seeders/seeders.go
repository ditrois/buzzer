package seeders

import (
	"app/models"
	"context"
	laravel "go.laravel.com"
	"go.laravel.com/model"
)

var All = []laravel.Seeder{{Name: "providers", Run: providers}}

func providers(ctx context.Context) error {
	providers := []models.Provider{
		{Slug: "indobuzzer-net", Name: "IndoBuzzer.net", Price: 500000, Posts: 100, Description: "Paket posting video siap unggah. Materi video disediakan pemesan; paket lebih besar memiliki tarif berbeda.", SourceURL: "https://www.indobuzzer.net/service/jasa-posting-tiktok", CheckedOn: "2026-12-06"},
		{Slug: "buzzerindo", Name: "BuzzerIndo", Price: 500000, Posts: 100, Description: "Posting video dari pemesan dengan laporan tautan. Jumlah pengikut minimum tidak ditentukan pada halaman layanan.", SourceURL: "https://buzzerindo.com/jasa-posting-tiktok/", CheckedOn: "2026-12-06"},
		{Slug: "jasamarketplace", Name: "Jasamarketplace", Price: 500000, Posts: 100, Description: "Paket awal posting TikTok. Minta rincian akun dan waktu pengerjaan sebelum memesan.", SourceURL: "https://jasamarketplace.id/jasa-posting-tiktok", CheckedOn: "2026-12-06"},
		{Slug: "igtrend", Name: "IGTrend", Price: 500000, Posts: 100, Description: "Paket awal untuk distribusi konten TikTok. Konfirmasikan cakupan dan ketentuan paket langsung ke penyedia.", SourceURL: "https://igtrend.id/jasa-posting-tiktok", CheckedOn: "2026-12-06"},
		{Slug: "buzzerbaik", Name: "BuzzerBaik", Price: 500000, Posts: 100, Description: "Paket Post Content TikTok dengan video siap unggah. Layanan repost merupakan produk terpisah.", SourceURL: "https://buzzerbaik.com/service/post-content-tiktok", CheckedOn: "2026-12-06"},
	}
	_, err := model.Upsert(ctx, providers, []string{"slug"}, "name", "price", "posts", "description", "source_url", "checked_on")
	return err
}
