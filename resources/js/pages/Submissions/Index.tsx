import App, { ActionForm, Empty, Evidence, Status } from '../../components/App';
import type { Submission, Claim } from '../../types/app';
import { money, number } from '../../types/app';
export default function Index({ submissions, claims }: { submissions: Submission[]; claims: Claim[] }) {
    return (
        <App
            title="Konten & hasilmu."
            description="Pantau review dan ajukan pertambahan views tanpa menghitung ulang pendapatan lama."
        >
            {submissions.length ? (
                <div className="stack">
                    {submissions.map((s) => {
                        const history = claims.filter((c) => c.submission_id === s.id);
                        const pending = history.some((c) => c.status === 'pending');
                        return (
                            <section className="panel" key={s.id}>
                                <div className="section-heading">
                                    <div>
                                        <span className="eyebrow">{s.campaign?.brand_name}</span>
                                        <h2>{s.campaign?.title ?? `Konten #${s.id}`}</h2>
                                    </div>
                                    <a
                                        className="text-link"
                                        href={s.post_url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                    >
                                        Buka konten ↗
                                    </a>
                                </div>
                                <div className="submission-summary">
                                    <div>
                                        <span>Views disetujui</span>
                                        <strong>{number(s.approved_views)}</strong>
                                    </div>
                                    <div>
                                        <span>Total pendapatan video</span>
                                        <strong>{money(s.paid_amount)}</strong>
                                    </div>
                                </div>
                                <div className="claim-history">
                                    {history.map((c) => (
                                        <div key={c.id} className="claim-row">
                                            <div>
                                                <b>Klaim #{c.id}</b>
                                                <small>
                                                    {number(c.total_views)} views diajukan / {number(c.verified_views)}{' '}
                                                    disetujui
                                                </small>
                                                {c.note && <p>{c.note}</p>}
                                            </div>
                                            <Evidence id={c.evidence_id} />
                                            <strong>{money(c.paid_amount)}</strong>
                                            <Status value={c.status} />
                                        </div>
                                    ))}
                                </div>
                                {!pending &&
                                s.campaign?.status === 'active' &&
                                s.paid_amount < s.campaign.max_per_video ? (
                                    <details>
                                        <summary>Ajukan pertambahan views →</summary>
                                        <ActionForm action={`/submissions/${s.id}/claims`} label="Ajukan klaim baru">
                                            <label>
                                                Total views terbaru
                                                <input
                                                    name="views"
                                                    type="number"
                                                    required
                                                    min={Math.max(s.approved_views + 1, s.campaign.min_views)}
                                                    max={1000000000}
                                                />
                                            </label>
                                            <label>
                                                Bukti analitik terbaru
                                                <input
                                                    name="proof"
                                                    type="file"
                                                    required
                                                    accept="image/png,image/jpeg,image/webp,video/mp4,video/webm"
                                                />
                                            </label>
                                            <p className="notice">
                                                Pembayaran dihitung dari total pendapatan yang baru dikurangi seluruh
                                                pendapatan video yang sudah dibayar.
                                            </p>
                                        </ActionForm>
                                    </details>
                                ) : pending ? (
                                    <p className="notice">Klaim terakhir masih dalam antrean review.</p>
                                ) : (
                                    <p className="notice">
                                        Kampanye tidak menerima klaim baru atau batas pendapatan video tercapai.
                                    </p>
                                )}
                            </section>
                        );
                    })}
                </div>
            ) : (
                <Empty>Belum ada konten. Ikuti kampanye dan kirim postingan pertama Anda.</Empty>
            )}
        </App>
    );
}
