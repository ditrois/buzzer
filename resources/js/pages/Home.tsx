import { Link } from '@inertiajs/react';
import App, { CampaignCard, Empty } from '../components/App';
import type { Campaign } from '../types/app';
export default function Home({ campaigns }: { campaigns: Campaign[] }) {
    return (
        <App>
            <section className="hero">
                <div className="hero-main">
                    <span className="eyebrow">
                        <i /> RUANG KREATIF, PELUANG BARU
                    </span>
                    <h1>
                        Kontenmu
                        <br />
                        punya <span>nilai.</span>
                        <em>✦</em>
                    </h1>
                    <p>
                        Temukan kampanye, buat konten yang kamu suka, dan dapatkan pendapatan dari views yang
                        terverifikasi.
                    </p>
                    <div className="hero-buttons">
                        <Link href="/register" className="button button-lime">
                            Saya kreator ↗
                        </Link>
                        <a className="button button-outline" href="#brand">
                            Saya brand →
                        </a>
                    </div>
                    <div className="hero-fine">Gratis mendaftar · Tarif jelas di setiap kampanye</div>
                </div>
                <div className="hero-display" aria-hidden="true">
                    <div className="hero-orbit" />
                    <div className="hero-orbit orbit-two" />
                    <span className="hero-star">✦</span>
                    <div className="hero-phone">
                        <div className="phone-camera" />
                        <div className="phone-top">
                            RUANG KREATORMU <span>✦</span>
                        </div>
                        <div className="phone-poster">
                            CREATE.
                            <br />
                            POST.
                            <br />
                            <span>EARN.</span>
                        </div>
                        <div className="phone-caption">
                            <span>Ide bagus layak dihargai.</span>
                            <strong>Giliran kamu →</strong>
                        </div>
                    </div>
                    <div className="hero-sticker">
                        Kreativitasmu.
                        <br />
                        <strong>Peluangmu.</strong> ✦
                    </div>
                </div>
            </section>
            <section className="steps-strip" id="cara-kerja">
                {[
                    ['01', 'Pilih kampanyemu', 'Baca brief, tarif CPM, dan ketentuan konten.'],
                    ['02', 'Posting & ajukan views', 'Kirim konten dan bukti analitik untuk diperiksa.'],
                    ['03', 'Terima pendapatan', 'Views disetujui masuk saldo; tarik via transfer manual.'],
                ].map(([n, title, desc]) => (
                    <div key={n}>
                        <span>{n}</span>
                        <div>
                            <h3>{title}</h3>
                            <p>{desc}</p>
                        </div>
                    </div>
                ))}
            </section>
            <section className="landing-section">
                <div className="section-heading">
                    <div>
                        <span className="eyebrow">TEMUKAN YANG COCOK</span>
                        <h2>Peluang buat konten berikutnya.</h2>
                    </div>
                    <Link href="/campaigns" className="text-link">
                        Semua kampanye ↗
                    </Link>
                </div>
                {campaigns.length ? (
                    <div className="campaign-grid">
                        {campaigns.map((c, i) => (
                            <CampaignCard campaign={c} index={i} key={c.id} />
                        ))}
                    </div>
                ) : (
                    <Empty>Belum ada kampanye aktif. Brand dapat membuat dan mengajukan kampanye pertamanya.</Empty>
                )}
            </section>
            <section className="brand-section" id="brand">
                <div>
                    <span className="eyebrow">UNTUK BRAND & BISNIS</span>
                    <h2>
                        Biar kreator membawa
                        <br />
                        ceritamu lebih jauh.
                    </h2>
                    <p>
                        Tentukan brief dan anggaran. Pantau konten, views terverifikasi, dan penggunaan dana dalam satu
                        dashboard.
                    </p>
                    <Link href="/register" className="button">
                        Buat akun brand ↗
                    </Link>
                </div>
                <div className="brand-points">
                    <div>
                        <b>01 /</b>
                        <h3>Anggaran dalam kendalimu</h3>
                        <p>Dana ditahan per kampanye, sisa anggaran dikembalikan saat ditutup.</p>
                    </div>
                    <div>
                        <b>02 /</b>
                        <h3>Bayar hasil yang diverifikasi</h3>
                        <p>Admin memeriksa bukti analitik sebelum pendapatan dikreditkan.</p>
                    </div>
                    <div>
                        <b>03 /</b>
                        <h3>Pelaporan yang terbuka</h3>
                        <p>Lihat penggunaan dana dan unduh laporan CSV konten kampanyemu.</p>
                    </div>
                </div>
            </section>
            <section className="cta">
                <span>✦</span>
                <h2>
                    Ide berikutnya bisa jadi
                    <br />
                    peluang berikutnya.
                </h2>
                <Link href="/register" className="button button-lime">
                    Mulai perjalananmu ↗
                </Link>
            </section>
        </App>
    );
}
