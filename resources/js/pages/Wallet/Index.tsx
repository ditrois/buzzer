import { usePage } from '@inertiajs/react';
import App, { ActionForm, Empty, Evidence, Status } from '../../components/App';
import type { Bank, Deposit, Ledger, Shared, Withdrawal } from '../../types/app';
import { money } from '../../types/app';
export default function Index({
    ledger,
    deposits,
    withdrawals,
    bank,
}: {
    ledger: Ledger[];
    deposits: Deposit[];
    withdrawals: Withdrawal[];
    bank: Bank | null;
}) {
    const u = usePage<Shared>().props.auth!;
    const brand = u.role === 'brand';
    return (
        <App
            title="Dompetmu, transparan."
            description="Semua nominal dalam rupiah. Transfer dan penarikan dikonfirmasi manual oleh admin."
        >
            <div className="wallet-hero">
                <span>SALDO TERSEDIA</span>
                <strong>{money(u.balance)}</strong>
                <p>
                    {brand ? 'Siap dialokasikan ke kampanye berikutnya.' : 'Saldo yang belum ditahan untuk penarikan.'}
                </p>
            </div>
            <div className="two-columns">
                <section className="panel">
                    <h2>{brand ? 'Top up melalui transfer' : 'Tarik pendapatan'}</h2>
                    {brand ? (
                        bank ? (
                            <>
                                <div className="bank-card">
                                    <small>REKENING PENERIMA</small>
                                    <strong>
                                        {bank.bank_name} / {bank.account_number}
                                    </strong>
                                    <span>a.n. {bank.account_holder}</span>
                                </div>
                                <p className="notice">
                                    Transfer dahulu ke rekening di atas. Pastikan nama penerima sesuai. Admin hanya
                                    menambah saldo setelah mencocokkan mutasi bank, bukan berdasarkan screenshot saja.
                                </p>
                                <ActionForm action="/deposits" label="Kirim bukti transfer">
                                    <label>
                                        Jumlah yang ditransfer (Rp)
                                        <input type="number" name="amount" required min={50000} max={1000000000} />
                                    </label>
                                    <label>
                                        Bukti transfer
                                        <input
                                            type="file"
                                            name="proof"
                                            required
                                            accept="image/png,image/jpeg,image/webp,application/pdf"
                                        />
                                        <small>Maks. 10 MB.</small>
                                    </label>
                                </ActionForm>
                            </>
                        ) : (
                            <div className="alert">
                                Rekening penerima belum diatur admin. Jangan lakukan transfer sampai rekening resmi
                                tampil di halaman ini.
                            </div>
                        )
                    ) : u.role === 'creator' ? (
                        <ActionForm action="/withdrawals" label="Ajukan penarikan →">
                            <label>
                                Nominal (Rp)
                                <input type="number" name="amount" required min={50000} max={u.balance} />
                                <small>Minimum Rp50.000. Dana ditahan saat pengajuan.</small>
                            </label>
                            <label>
                                Bank / e-wallet
                                <input
                                    name="bank"
                                    required
                                    maxLength={50}
                                    placeholder="BCA / Mandiri / DANA / lainnya"
                                />
                            </label>
                            <label>
                                Nomor rekening / e-wallet
                                <input
                                    name="number"
                                    inputMode="numeric"
                                    pattern="[0-9]{6,30}"
                                    required
                                    maxLength={30}
                                />
                            </label>
                            <label>
                                Nama pemilik rekening
                                <input name="holder" required maxLength={100} />
                            </label>
                            <label className="checkbox">
                                <input type="checkbox" required />
                                Saya telah memeriksa nomor dan nama penerima.
                            </label>
                        </ActionForm>
                    ) : (
                        <p>Saldo admin tidak digunakan untuk transaksi.</p>
                    )}
                </section>
                <section className="panel">
                    <h2>{brand ? 'Riwayat top up' : 'Riwayat penarikan'}</h2>
                    {brand ? (
                        deposits.length ? (
                            deposits.map((d) => (
                                <div className="transfer-row" key={d.id}>
                                    <div className="row">
                                        <strong>{money(d.amount)}</strong>
                                        <Status value={d.status} />
                                    </div>
                                    <Evidence id={d.evidence_id} />
                                    {d.reference && <small>Referensi: {d.reference}</small>}
                                    {d.note && <p>{d.note}</p>}
                                </div>
                            ))
                        ) : (
                            <Empty>Belum ada pengajuan top up.</Empty>
                        )
                    ) : withdrawals.length ? (
                        withdrawals.map((w) => (
                            <div className="transfer-row" key={w.id}>
                                <div className="row">
                                    <strong>{money(w.amount)}</strong>
                                    <Status value={w.status} />
                                </div>
                                <small>{w.preview}</small>
                                {w.reference && <small>Referensi transfer: {w.reference}</small>}
                                {w.note && <p>{w.note}</p>}
                            </div>
                        ))
                    ) : (
                        <Empty>Belum ada pengajuan penarikan.</Empty>
                    )}
                </section>
            </div>
            <section className="panel">
                <div className="section-heading">
                    <h2>Catatan transaksi</h2>
                    <span className="meta">200 transaksi terakhir</span>
                </div>
                {ledger.length ? (
                    <div className="table-wrap">
                        <table>
                            <thead>
                                <tr>
                                    <th>Tanggal</th>
                                    <th>Keterangan</th>
                                    <th>Perubahan saldo</th>
                                </tr>
                            </thead>
                            <tbody>
                                {ledger.map((l) => (
                                    <tr key={l.id}>
                                        <td>{new Date(l.created_at).toLocaleString('id-ID')}</td>
                                        <td>{l.description}</td>
                                        <td className={l.amount > 0 ? 'positive' : ''}>
                                            {l.amount > 0 ? '+' : ''}
                                            {money(l.amount)}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : (
                    <Empty>Belum ada perubahan saldo.</Empty>
                )}
            </section>
        </App>
    );
}
