import App, { ActionForm, Empty, Evidence, Status } from '../../components/App';
import type { Account } from '../../types/app';
import { labels } from '../../types/app';
export default function Index({ accounts }: { accounts: Account[] }) {
    return (
        <App title="Ruang akun sosialmu." description="Buktikan kepemilikan akun sebelum mengirim konten kampanye.">
            <div className="detail-grid">
                <section className="stack">
                    {accounts.length ? (
                        accounts.map((a) => (
                            <article className="panel" key={a.id}>
                                <div className="row">
                                    <div>
                                        <span className="eyebrow">{labels[a.platform]}</span>
                                        <h2>@{a.handle}</h2>
                                    </div>
                                    <Status value={a.status} />
                                </div>
                                <a className="text-link" target="_blank" rel="noopener noreferrer" href={a.profile_url}>
                                    Buka profil ↗
                                </a>
                                {a.note && <div className="alert">{a.note}</div>}
                                <Evidence id={a.evidence_id} />
                                {a.status === 'rejected' && (
                                    <details>
                                        <summary>Kirim bukti kepemilikan baru →</summary>
                                        <ActionForm action={`/accounts/${a.id}/resubmit`} label="Ajukan ulang">
                                            <input type="hidden" name="platform" value={a.platform} />
                                            <input type="hidden" name="handle" value={a.handle} />
                                            <label>
                                                Bukti baru
                                                <input
                                                    type="file"
                                                    name="proof"
                                                    required
                                                    accept="image/png,image/jpeg,image/webp,video/mp4,video/webm"
                                                />
                                            </label>
                                        </ActionForm>
                                    </details>
                                )}
                            </article>
                        ))
                    ) : (
                        <Empty>Belum ada akun sosial. Tambahkan akun milik Anda sendiri.</Empty>
                    )}
                </section>
                <section className="panel">
                    <h2>Tambahkan akun</h2>
                    <p className="muted">Verifikasi kepemilikan saat ini dilakukan manual, bukan melalui OAuth.</p>
                    <ActionForm action="/accounts" label="Ajukan verifikasi →">
                        <label>
                            Platform
                            <select name="platform">
                                <option value="tiktok">TikTok</option>
                                <option value="instagram">Instagram</option>
                                <option value="threads">Threads</option>
                            </select>
                        </label>
                        <label>
                            Username
                            <input name="handle" placeholder="username tanpa @" required maxLength={32} />
                        </label>
                        <label>
                            Bukti kepemilikan
                            <input
                                type="file"
                                name="proof"
                                required
                                accept="image/png,image/jpeg,image/webp,video/mp4,video/webm"
                            />
                            <small>
                                Maks. 50 MB. Tampilkan profil, halaman edit profil, dan analitik dari akun yang sedang
                                login dalam satu rekaman. Jangan sertakan kata sandi atau kode OTP.
                            </small>
                        </label>
                        <p className="notice">
                            Admin memeriksa kesesuaian username dan akses ke analitik. Anda tidak perlu memberikan
                            password akun sosial.
                        </p>
                    </ActionForm>
                </section>
            </div>
        </App>
    );
}
