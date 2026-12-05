import { Link, usePage } from '@inertiajs/react';
import App, { ActionForm, Status } from '../../components/App';
import type { Campaign, Account, Shared, Submission } from '../../types/app';
import { money, number, labels } from '../../types/app';
export default function Show({
    campaign: c,
    joined,
    accounts,
    submissions,
}: {
    campaign: Campaign;
    joined: boolean;
    accounts: Account[];
    submissions: Submission[];
}) {
    const u = usePage<Shared>().props.auth;
    const accepting =
        c.status === 'active' &&
        c.end_date >= new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Makassar' }).format(new Date()) &&
        c.spent < c.budget;
    return (
        <App title={c.title} description={`${c.brand_name} / ${c.category} / ${labels[c.platform]}`}>
            <div className="detail-grid">
                <div className="stack">
                    <section className="panel">
                        <div className="row">
                            <span className="eyebrow">BRIEF KAMPANYE</span>
                            <Status value={c.status} />
                        </div>
                        <h2>Ruang untuk ceritamu.</h2>
                        <p className="preline">{c.brief}</p>
                        {c.asset_url && (
                            <a
                                href={c.asset_url}
                                target="_blank"
                                rel="noopener noreferrer"
                                className="button button-soft"
                            >
                                Buka materi kampanye ↗
                            </a>
                        )}
                        {c.hashtags && <div className="hashtag-box">{c.hashtags}</div>}
                        <p className="notice">
                            Gunakan materi yang berhak Anda gunakan. Konten berbayar harus diberi disclosure sesuai
                            aturan platform. Views bot, pembelian views, dan konten duplikat tidak memenuhi syarat.
                        </p>
                        {c.review_note && <div className="alert">Catatan admin: {c.review_note}</div>}
                    </section>
                    {u?.role === 'creator' && joined && accepting && (
                        <section className="panel">
                            <h2>Kirim konten & klaim views</h2>
                            <p className="muted">
                                Views diperiksa manual dari rekaman/screenshot analitik akun milik Anda.
                            </p>
                            {accounts.length ? (
                                <ActionForm action="/submissions" label="Kirim untuk review →">
                                    <input type="hidden" name="campaign_id" value={c.id} />
                                    <label>
                                        Akun terverifikasi
                                        <select name="account_id">
                                            {accounts.map((a) => (
                                                <option value={a.id} key={a.id}>
                                                    @{a.handle} · {labels[a.platform]}
                                                </option>
                                            ))}
                                        </select>
                                    </label>
                                    <label>
                                        Tautan postingan
                                        <input
                                            name="post_url"
                                            type="url"
                                            placeholder="https://www.tiktok.com/@username/video/…"
                                            required
                                            maxLength={1000}
                                        />
                                    </label>
                                    <label>
                                        Total views saat ini
                                        <input type="number" name="views" min={c.min_views} max={1000000000} required />
                                    </label>
                                    <label>
                                        Bukti analitik
                                        <input
                                            type="file"
                                            name="proof"
                                            required
                                            accept="image/png,image/jpeg,image/webp,video/mp4,video/webm"
                                        />
                                        <small>Screenshot atau rekaman analitik. Maks. 50 MB.</small>
                                    </label>
                                </ActionForm>
                            ) : (
                                <div className="alert">
                                    Tambahkan dan verifikasikan akun {labels[c.platform]} terlebih dahulu.{' '}
                                    <Link href="/accounts">Kelola akun →</Link>
                                </div>
                            )}
                        </section>
                    )}
                    {u && (u.id === c.brand_id || u.role === 'admin') && (
                        <section className="panel">
                            <h2>Konten kampanye</h2>
                            <p className="muted">200 konten terakhir. Unduh laporan CSV untuk seluruh konten.</p>
                            {submissions.length ? (
                                <div className="table-wrap">
                                    <table>
                                        <thead>
                                            <tr>
                                                <th>Konten</th>
                                                <th>Views disetujui</th>
                                                <th>Pendapatan kreator</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {submissions.map((s) => (
                                                <tr key={s.id}>
                                                    <td>
                                                        <a
                                                            className="text-link"
                                                            href={s.post_url}
                                                            target="_blank"
                                                            rel="noopener noreferrer"
                                                        >
                                                            Konten #{s.id} ↗
                                                        </a>
                                                    </td>
                                                    <td>{number(s.approved_views)}</td>
                                                    <td>{money(s.paid_amount)}</td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            ) : (
                                <p className="muted">Belum ada konten dikirim.</p>
                            )}
                        </section>
                    )}
                </div>
                <aside className="stack">
                    <section className="panel rate-panel">
                        <span className="eyebrow">PENDAPATAN KONTEN</span>
                        <div className="big-rate">{money(c.cpm)}</div>
                        <p>per 1.000 views terverifikasi</p>
                        <dl>
                            <div>
                                <dt>Minimum klaim</dt>
                                <dd>{number(c.min_views)} views</dd>
                            </div>
                            <div>
                                <dt>Maksimum per video</dt>
                                <dd>{money(c.max_per_video)}</dd>
                            </div>
                            <div>
                                <dt>Sisa anggaran</dt>
                                <dd>{money(Math.max(0, c.budget - c.spent))}</dd>
                            </div>
                            <div>
                                <dt>Berakhir (WITA)</dt>
                                <dd>{c.end_date}</dd>
                            </div>
                        </dl>
                        {!u ? (
                            <Link href="/register" className="button full">
                                Daftar untuk bergabung ↗
                            </Link>
                        ) : u.role === 'creator' && !joined && accepting ? (
                            <ActionForm action={`/campaigns/${c.id}/join`} label="Ikut kampanye →">
                                <p className="muted">Dengan bergabung, Anda setuju mengikuti brief kampanye ini.</p>
                            </ActionForm>
                        ) : u.role === 'creator' ? (
                            <div className="alert">
                                {!accepting
                                    ? 'Kampanye sedang tidak menerima konten.'
                                    : '✓ Sudah bergabung. Kirim konten melalui formulir di halaman ini.'}
                            </div>
                        ) : null}
                    </section>
                    {u && (u.id === c.brand_id || u.role === 'admin') && (
                        <section className="panel">
                            <h3>Pengelolaan kampanye</h3>
                            {c.status === 'draft' && u.role === 'brand' && (
                                <>
                                    <Link className="text-link" href={`/campaigns/${c.id}/edit`}>
                                        Edit draft ↗
                                    </Link>
                                    <ActionForm action={`/campaigns/${c.id}/status`} label="Tahan anggaran & ajukan">
                                        <input type="hidden" name="status" value="review" />
                                        <p className="muted">{money(c.budget)} ditahan dari saldo brand.</p>
                                    </ActionForm>
                                </>
                            )}
                            {['active', 'paused'].includes(c.status) && u.role === 'brand' && (
                                <>
                                    <ActionForm
                                        action={`/campaigns/${c.id}/status`}
                                        label={c.status === 'active' ? 'Jeda kampanye' : 'Lanjutkan kampanye'}
                                    >
                                        <input
                                            type="hidden"
                                            name="status"
                                            value={c.status === 'active' ? 'paused' : 'active'}
                                        />
                                    </ActionForm>
                                    <ActionForm action={`/campaigns/${c.id}/status`} label="Tutup & kembalikan sisa">
                                        <input type="hidden" name="status" value="closed" />
                                        <label className="checkbox">
                                            <input type="checkbox" required />
                                            Saya memahami kampanye akan ditutup dan sisa anggaran dikembalikan setelah
                                            seluruh klaim selesai.
                                        </label>
                                    </ActionForm>
                                </>
                            )}
                            <a href={`/campaigns/${c.id}/report`} className="text-link">
                                Unduh laporan CSV ↓
                            </a>
                        </section>
                    )}
                </aside>
            </div>
        </App>
    );
}
