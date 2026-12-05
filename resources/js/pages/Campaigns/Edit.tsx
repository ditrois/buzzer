import { Link } from '@inertiajs/react';
import App, { ActionForm } from '../../components/App';
import type { Campaign } from '../../types/app';
export default function Edit({ campaign: c }: { campaign: Campaign | null }) {
    return (
        <App
            title={c ? 'Edit kampanye' : 'Mulai cerita baru.'}
            description="Tentukan brief dan aturan yang jelas sebelum mengajukan kampanye."
            action={
                c ? (
                    <Link className="button" href={`/campaigns/${c.id}`}>
                        Pratinjau & ajukan →
                    </Link>
                ) : undefined
            }
        >
            <div className="panel form-panel">
                <ActionForm
                    reset={false}
                    key={c?.id ?? 'new'}
                    action={c ? `/campaigns/${c.id}/edit` : '/campaigns'}
                    label="Simpan draft →"
                >
                    <div className="form-grid">
                        <label>
                            Judul kampanye
                            <input name="title" defaultValue={c?.title} required maxLength={120} />
                        </label>
                        <label>
                            Nama brand / artis
                            <input name="brand_name" defaultValue={c?.brand_name} required maxLength={100} />
                        </label>
                        <label>
                            Kategori
                            <select name="category" defaultValue={c?.category ?? 'Brand'}>
                                {['Brand', 'Musik', 'Properti', 'Film', 'Lifestyle', 'Event'].map((s) => (
                                    <option key={s}>{s}</option>
                                ))}
                            </select>
                        </label>
                        <label>
                            Platform
                            <select name="platform" defaultValue={c?.platform ?? 'tiktok'}>
                                <option value="tiktok">TikTok</option>
                                <option value="instagram">Instagram</option>
                                <option value="threads">Threads</option>
                            </select>
                        </label>
                    </div>
                    <label>
                        Brief & aturan konten
                        <textarea
                            name="brief"
                            rows={7}
                            required
                            minLength={30}
                            maxLength={15000}
                            defaultValue={c?.brief}
                            placeholder="Tujuan, pesan utama, gaya video, durasi, materi yang boleh digunakan, disclosure iklan, dan hal yang tidak diperbolehkan."
                        />
                    </label>
                    <label>
                        Tautan materi (opsional)
                        <input
                            type="url"
                            name="asset_url"
                            defaultValue={c?.asset_url}
                            placeholder="https://…"
                            maxLength={1000}
                        />
                    </label>
                    <label>
                        Hashtag / mention (opsional)
                        <input name="hashtags" defaultValue={c?.hashtags} maxLength={500} />
                    </label>
                    <div className="form-grid">
                        <label>
                            CPM (Rp / 1.000 views)
                            <input
                                type="number"
                                name="cpm"
                                min={100}
                                max={1000000}
                                defaultValue={c?.cpm ?? 5000}
                                required
                            />
                        </label>
                        <label>
                            Total anggaran (Rp)
                            <input
                                type="number"
                                name="budget"
                                min={50000}
                                max={1000000000}
                                defaultValue={c?.budget ?? 1000000}
                                required
                            />
                        </label>
                        <label>
                            Minimum views per klaim
                            <input
                                type="number"
                                name="min_views"
                                min={100}
                                max={1000000}
                                defaultValue={c?.min_views ?? 1000}
                                required
                            />
                        </label>
                        <label>
                            Batas pendapatan per video (Rp)
                            <input
                                type="number"
                                name="max_per_video"
                                min={1000}
                                max={1000000000}
                                defaultValue={c?.max_per_video ?? 250000}
                                required
                            />
                        </label>
                        <label>
                            Tanggal akhir
                            <input type="date" name="end_date" defaultValue={c?.end_date} required />
                        </label>
                    </div>
                    <p className="notice">
                        Draft belum menggunakan saldo. Saat diajukan, anggaran ditahan dan admin memeriksa brief sebelum
                        kampanye ditayangkan. Tarif dan anggaran tidak dapat diubah setelah diajukan.
                    </p>
                </ActionForm>
            </div>
        </App>
    );
}
