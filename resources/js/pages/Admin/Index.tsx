import { useState } from 'react';
import { Link } from '@inertiajs/react';
import App, { ActionForm, Empty, Evidence } from '../../components/App';
import type { Account, Bank, Campaign, Claim, Deposit, User, Withdrawal } from '../../types/app';
import { money, number, labels } from '../../types/app';
type Payout = { withdrawal: Withdrawal; destination: { bank: string; number: string; holder: string } };
type Log = { id: number; actor_id: number; action: string; details: string; created_at: string };
function Review({ kind, id, views = 0 }: { kind: string; id: number; views?: number }) {
    const [decision, setDecision] = useState('approve');
    const finance = kind === 'deposit' || kind === 'withdrawal';
    return (
        <ActionForm action="/admin/reviews" label="Simpan keputusan">
            <input type="hidden" name="kind" value={kind} />
            <input type="hidden" name="id" value={id} />
            <label>
                Keputusan
                <select name="decision" value={decision} onChange={(e) => setDecision(e.target.value)}>
                    <option value="approve">{kind === 'withdrawal' ? 'Sudah ditransfer' : 'Setujui'}</option>
                    <option value="reject">Tolak</option>
                </select>
            </label>
            {kind === 'claim' && decision === 'approve' && (
                <label>
                    Total views yang sudah diverifikasi
                    <input name="views" type="number" required min={1} max={views} defaultValue={views} />
                </label>
            )}
            {finance && decision === 'approve' && (
                <>
                    <label>
                        Referensi mutasi bank
                        <input
                            name="reference"
                            required
                            maxLength={150}
                            placeholder="Referensi unik dari mutasi/transaksi bank"
                        />
                    </label>
                    <label className="checkbox">
                        <input name="confirmed" type="checkbox" value="1" required />
                        Saya sudah memastikan uang{' '}
                        {kind === 'deposit' ? 'diterima di rekening' : 'berhasil dikirim ke penerima'}.
                    </label>
                </>
            )}
            <label>
                Catatan / alasan
                <textarea name="note" rows={2} required={decision === 'reject'} maxLength={2000} />
            </label>
        </ActionForm>
    );
}
export default function Index({
    campaigns,
    claims,
    accounts,
    deposits,
    payouts,
    logs,
    users,
    bank,
}: {
    campaigns: Campaign[];
    claims: Claim[];
    accounts: Account[];
    deposits: Deposit[];
    payouts: Payout[];
    logs: Log[];
    users: User[];
    bank: Bank | null;
}) {
    const [tab, setTab] = useState('campaign');
    const counts: Record<string, number> = {
        campaign: campaigns.length,
        claim: claims.length,
        account: accounts.length,
        deposit: deposits.length,
        withdrawal: payouts.length,
    };
    const names: Record<string, string> = {
        campaign: 'Kampanye',
        claim: 'Klaim views',
        account: 'Akun sosial',
        deposit: 'Top up',
        withdrawal: 'Penarikan',
        settings: 'Pengaturan',
        audit: 'Audit',
    };
    const name = (id: number) => users.find((u) => u.id === id)?.name ?? `User #${id}`;
    return (
        <App title="Pusat operasional." description="Periksa bukti, rekam keputusan, dan jaga setiap perpindahan dana.">
            <div className="admin-tabs">
                {Object.entries(names).map(([key, label]) => (
                    <button className={tab === key ? 'selected' : ''} onClick={() => setTab(key)} key={key}>
                        {label}
                        {counts[key] !== undefined && <span>{counts[key]}</span>}
                    </button>
                ))}
            </div>
            <div className="review-grid">
                {tab === 'campaign' &&
                    (campaigns.length ? (
                        campaigns.map((c) => (
                            <article className="panel" key={c.id}>
                                <span className="eyebrow">
                                    {c.brand_name} · {labels[c.platform]}
                                </span>
                                <h2>{c.title}</h2>
                                <p className="preline">{c.brief}</p>
                                <p>
                                    Anggaran {money(c.budget)} · CPM {money(c.cpm)}
                                    <br />
                                    Batas/video {money(c.max_per_video)} · Berakhir {c.end_date}
                                </p>
                                <Link href={`/campaigns/${c.id}`} className="text-link">
                                    Lihat seluruh brief ↗
                                </Link>
                                <Review kind="campaign" id={c.id} />
                            </article>
                        ))
                    ) : (
                        <Empty>Tidak ada kampanye menunggu.</Empty>
                    ))}
                {tab === 'account' &&
                    (accounts.length ? (
                        accounts.map((a) => (
                            <article className="panel" key={a.id}>
                                <span className="eyebrow">
                                    {name(a.user_id)} · {labels[a.platform]}
                                </span>
                                <h2>@{a.handle}</h2>
                                <a className="text-link" href={a.profile_url} target="_blank" rel="noopener noreferrer">
                                    Periksa profil ↗
                                </a>
                                <Evidence id={a.evidence_id} />
                                <p className="notice">
                                    Cocokkan profil dan bukti akses akun sebelum memberi status terverifikasi.
                                </p>
                                <Review kind="account" id={a.id} />
                            </article>
                        ))
                    ) : (
                        <Empty>Tidak ada akun menunggu.</Empty>
                    ))}
                {tab === 'claim' &&
                    (claims.length ? (
                        claims.map((c) => (
                            <article className="panel" key={c.id}>
                                <span className="eyebrow">
                                    {name(c.user_id)} · {c.campaign?.title}
                                </span>
                                <h2>{number(c.total_views)} views diajukan</h2>
                                <p>
                                    Sudah dibayar: {number(c.submission?.approved_views ?? 0)} views /{' '}
                                    {money(c.submission?.paid_amount ?? 0)}
                                </p>
                                <p>Sisa anggaran: {money((c.campaign?.budget ?? 0) - (c.campaign?.spent ?? 0))}</p>
                                <a
                                    href={c.submission?.post_url}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="text-link"
                                >
                                    Buka postingan ↗
                                </a>
                                <Evidence id={c.evidence_id} />
                                <p className="notice">
                                    Periksa kepemilikan konten, brief, disclosure, periode, views organik, dan analitik.
                                    Jangan menerima jumlah yang diklaim tanpa bukti.
                                </p>
                                <Review kind="claim" id={c.id} views={c.total_views} />
                            </article>
                        ))
                    ) : (
                        <Empty>Tidak ada klaim menunggu.</Empty>
                    ))}
                {tab === 'deposit' &&
                    (deposits.length ? (
                        deposits.map((d) => (
                            <article className="panel" key={d.id}>
                                <span className="eyebrow">
                                    TOP UP #{d.id} · {name(d.user_id)}
                                </span>
                                <h2>{money(d.amount)}</h2>
                                <Evidence id={d.evidence_id} />
                                <p className="notice">
                                    Screenshot bukan bukti bahwa dana telah diterima. Cocokkan nominal dan referensi
                                    unik dengan mutasi rekening penerima.
                                </p>
                                <Review kind="deposit" id={d.id} />
                            </article>
                        ))
                    ) : (
                        <Empty>Tidak ada transfer menunggu.</Empty>
                    ))}
                {tab === 'withdrawal' &&
                    (payouts.length ? (
                        payouts.map(({ withdrawal: w, destination: d }) => (
                            <article className="panel" key={w.id}>
                                <span className="eyebrow">
                                    PENARIKAN #{w.id} · {name(w.user_id)}
                                </span>
                                <h2>{money(w.amount)}</h2>
                                <div className="bank-card">
                                    <strong>
                                        {d.bank} / {d.number}
                                    </strong>
                                    <span>a.n. {d.holder}</span>
                                </div>
                                <p className="notice">
                                    Lakukan transfer di aplikasi bank secara terpisah. Tandai sudah ditransfer hanya
                                    setelah transaksi berhasil. Penolakan akan mengembalikan dana ke saldo kreator.
                                </p>
                                <Review kind="withdrawal" id={w.id} />
                            </article>
                        ))
                    ) : (
                        <Empty>Tidak ada penarikan menunggu.</Empty>
                    ))}
            </div>
            {tab === 'settings' && (
                <section className="panel narrow">
                    <h2>Rekening penerima top up</h2>
                    <p className="muted">
                        Rekening ini ditampilkan kepada brand yang login. Perubahan dicatat dalam audit.
                    </p>
                    <ActionForm reset={false} action="/admin/settings" label="Simpan rekening">
                        <label>
                            Bank
                            <input name="bank_name" required defaultValue={bank?.bank_name} maxLength={50} />
                        </label>
                        <label>
                            Nomor rekening
                            <input
                                name="account_number"
                                required
                                defaultValue={bank?.account_number}
                                pattern="[0-9]{6,30}"
                                maxLength={30}
                            />
                        </label>
                        <label>
                            Nama pemilik rekening
                            <input name="account_holder" required defaultValue={bank?.account_holder} maxLength={100} />
                        </label>
                    </ActionForm>
                </section>
            )}
            {tab === 'audit' && (
                <section className="panel">
                    <h2>Audit aktivitas</h2>
                    <div className="table-wrap">
                        <table>
                            <thead>
                                <tr>
                                    <th>Waktu</th>
                                    <th>Pelaku</th>
                                    <th>Aksi</th>
                                    <th>Detail</th>
                                </tr>
                            </thead>
                            <tbody>
                                {logs.map((l) => (
                                    <tr key={l.id}>
                                        <td>{new Date(l.created_at).toLocaleString('id-ID')}</td>
                                        <td>{name(l.actor_id)}</td>
                                        <td>{l.action}</td>
                                        <td>{l.details}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </section>
            )}
        </App>
    );
}
