import { Form } from '@inertiajs/react';
import App, { CampaignCard, Empty } from '../../components/App';
import type { Campaign } from '../../types/app';
export default function Index({
    campaigns,
    filters,
}: {
    campaigns: Campaign[];
    filters: { q: string; platform: string; category: string };
}) {
    return (
        <App title="Temukan kampanyemu." description="Pilih cerita yang ingin kamu bawa lebih jauh.">
            <Form action="/campaigns" method="get" className="filter-bar">
                <label className="grow">
                    Cari kampanye
                    <input
                        type="search"
                        name="q"
                        placeholder="Musik, brand, atau judul kampanye…"
                        defaultValue={filters.q}
                        maxLength={100}
                    />
                </label>
                <label>
                    Platform
                    <select name="platform" defaultValue={filters.platform}>
                        <option value="">Semua platform</option>
                        <option value="tiktok">TikTok</option>
                        <option value="instagram">Instagram</option>
                        <option value="threads">Threads</option>
                    </select>
                </label>
                <label>
                    Kategori
                    <select name="category" defaultValue={filters.category}>
                        <option value="">Semua kategori</option>
                        {['Brand', 'Musik', 'Properti', 'Film', 'Lifestyle', 'Event'].map((c) => (
                            <option key={c}>{c}</option>
                        ))}
                    </select>
                </label>
                <button className="button">Cari ↗</button>
            </Form>
            <div className="row section-heading">
                <p className="muted">{campaigns.length} kampanye aktif</p>
                <span className="meta">Tarif per 1.000 views terverifikasi</span>
            </div>
            {campaigns.length ? (
                <div className="campaign-grid">
                    {campaigns.map((c, i) => (
                        <CampaignCard campaign={c} index={i} key={c.id} />
                    ))}
                </div>
            ) : (
                <Empty>Belum ada kampanye yang sesuai. Coba ubah filter atau kembali lagi nanti.</Empty>
            )}
        </App>
    );
}
