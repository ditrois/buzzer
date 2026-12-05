import { Link, usePage } from '@inertiajs/react';
import App, { CampaignCard, Empty, Status } from '../components/App';
import type { Campaign, Claim, Ledger, Shared } from '../types/app';
import { money, number } from '../types/app';
export default function Dashboard({
    campaigns,
    claims,
    stats,
    ledger,
}: {
    campaigns: Campaign[];
    claims: Claim[];
    stats: {
        active_campaigns: number;
        joined_campaigns: number;
        spent: number;
        approved_views: number;
        earned: number;
    };
    ledger: Ledger[];
}) {
    const user = usePage<Shared>().props.auth!;
    const brand = user.role === 'brand';
    return (
        <App
            title={`Halo, ${user.name.split(' ')[0]}.`}
            description={
                brand
                    ? 'Bawa cerita brand-mu ke ruang kreatif yang lebih luas.'
                    : 'Saatnya bikin sesuatu yang bernilai.'
            }
            action={
                <Link className="button" href={brand ? '/campaigns/create' : '/campaigns'}>
                    {brand ? '+ Buat kampanye' : 'Temukan kampanye ↗'}
                </Link>
            }
        >
            <div className="stats-grid">
                <div className="stat">
                    <span>Saldo tersedia</span>
                    <strong>{money(user.balance)}</strong>
                    <Link href="/wallet">{brand ? 'Top up saldo' : 'Kelola penarikan'} ↗</Link>
                </div>
                <div className="stat">
                    <span>{brand ? 'Kampanye aktif' : 'Kampanye diikuti'}</span>
                    <strong>{brand ? stats.active_campaigns : stats.joined_campaigns}</strong>
                    <small>{brand ? 'Kampanye yang sedang berjalan' : 'Ruang untuk konten berikutnya'}</small>
                </div>
                <div className="stat">
                    <span>{brand ? 'Anggaran digunakan' : 'Views disetujui'}</span>
                    <strong>{brand ? money(stats.spent) : number(stats.approved_views)}</strong>
                    <small>{brand ? 'Hanya hasil terverifikasi' : 'Total kumulatif seluruh konten'}</small>
                </div>
            </div>
            <div className="dashboard-banner">
                <div>
                    <span className="eyebrow">
                        {brand ? 'BRIEF JELAS, KOLABORASI LEBIH BAIK' : 'KREATIVITAS DIMULAI DARI KAMU'}
                    </span>
                    <h2>{brand ? 'Cerita bagus butuh suara yang tepat.' : 'Konten kecil, peluang besar.'}</h2>
                    <p>
                        {brand
                            ? 'Tulis brief yang mudah diikuti dan tentukan tarif yang sesuai.'
                            : 'Pilih kampanye yang cocok, baca brief, lalu buat dengan gayamu.'}
                    </p>
                </div>
                <span aria-hidden="true">✦</span>
            </div>
            <section>
                <div className="section-heading">
                    <h2>{brand ? 'Kampanye saya' : 'Kampanye pilihan'}</h2>
                    <Link href="/campaigns" className="text-link">
                        Jelajahi ↗
                    </Link>
                </div>
                {campaigns.length ? (
                    <div className="campaign-grid">
                        {campaigns.map((c, i) => (
                            <CampaignCard campaign={c} index={i} key={c.id} />
                        ))}
                    </div>
                ) : (
                    <Empty>{brand ? 'Buat draft kampanye pertama Anda.' : 'Belum ada kampanye aktif.'}</Empty>
                )}
            </section>
            <div className="two-columns">
                <section className="panel">
                    <div className="section-heading">
                        <h3>Aktivitas dompet</h3>
                        <Link href="/wallet" className="text-link">
                            Semua ↗
                        </Link>
                    </div>
                    {ledger.length ? (
                        ledger.map((l) => (
                            <div className="list-row" key={l.id}>
                                <div>
                                    <b>{l.description}</b>
                                    <small>{new Date(l.created_at).toLocaleDateString('id-ID')}</small>
                                </div>
                                <strong className={l.amount > 0 ? 'positive' : ''}>
                                    {l.amount > 0 ? '+' : ''}
                                    {money(l.amount)}
                                </strong>
                            </div>
                        ))
                    ) : (
                        <Empty>Belum ada transaksi.</Empty>
                    )}
                </section>
                <section className="panel">
                    <div className="section-heading">
                        <h3>{brand ? 'Cara mulai kampanye' : 'Klaim terakhir'}</h3>
                    </div>
                    {brand ? (
                        <ol className="guide-list">
                            <li>Atur saldo melalui transfer ke rekening yang ditampilkan di dompet.</li>
                            <li>Kirim bukti transfer, lalu tunggu konfirmasi admin.</li>
                            <li>Buat draft, ajukan anggaran, dan tunggu persetujuan kampanye.</li>
                        </ol>
                    ) : claims.length ? (
                        claims.slice(0, 5).map((c) => (
                            <div className="list-row" key={c.id}>
                                <div>
                                    <b>{c.campaign?.title ?? `Klaim #${c.id}`}</b>
                                    <small>
                                        {number(c.total_views)} views diajukan · {money(c.paid_amount)} dibayar
                                    </small>
                                </div>
                                <Status value={c.status} />
                            </div>
                        ))
                    ) : (
                        <Empty>Konten dan klaim pertama Anda akan tampil di sini.</Empty>
                    )}
                </section>
            </div>
        </App>
    );
}
