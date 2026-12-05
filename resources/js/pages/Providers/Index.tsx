import { Link, router } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

type Provider = {
    id: number;
    name: string;
    price: number;
    posts: number;
    description: string;
    source_url: string;
    checked_on: string;
};
type Filters = { q: string; budget: number; sort: string };
const rupiah = (amount: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(amount);

export default function Index({ providers, filters }: { providers: Provider[]; filters: Filters }) {
    const [query, setQuery] = useState(filters.q);
    const [budget, setBudget] = useState(String(filters.budget || ''));
    const [sort, setSort] = useState(filters.sort);
    function search(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        router.get('/', { q: query, budget, sort });
    }
    return (
        <div className="site-shell">
            <header className="site-header">
                <Link href="/" className="brand">
                    <span className="brand-icon">b</span>buzzer<span className="brand-dot">.</span>
                </Link>
                <span className="header-note">
                    <span className="status-dot" /> Katalog TikTok Indonesia
                </span>
                <a href="#katalog" className="header-link">
                    Lihat penyedia <span aria-hidden="true">↗</span>
                </a>
            </header>
            <main>
                <section className="hero">
                    <div className="hero-copy">
                        <span className="eyebrow">
                            <span aria-hidden="true">✦</span> TEMUKAN PARTNER KONTENMU
                        </span>
                        <h1>
                            Konten siap.
                            <br />
                            Cari yang bantu
                            <br />
                            <span>menyebarkannya.</span>
                        </h1>
                        <p>
                            Bandingkan jasa posting TikTok dalam satu tempat. Lihat harga paket, jumlah posting, dan
                            sumber penawarannya.
                        </p>
                        <a href="#katalog" className="primary-link">
                            Jelajahi katalog <span aria-hidden="true">↓</span>
                        </a>
                        <div className="hero-caption">Harga terbuka. Pilihan di tanganmu.</div>
                    </div>
                    <div className="hero-visual" aria-hidden="true">
                        <div className="orbit orbit-one" />
                        <div className="orbit orbit-two" />
                        <span className="spark spark-one">✦</span>
                        <span className="spark spark-two">✦</span>
                        <div className="floating-tag tag-top">
                            <span>▶</span> TikTok posting
                        </div>
                        <div className="preview-card">
                            <div className="preview-top">
                                <div className="preview-logo">b.</div>
                                <span>PAKET AWAL</span>
                            </div>
                            <div className="preview-price">
                                100 <span>posting</span>
                            </div>
                            <div className="preview-rule" />
                            <div className="preview-bottom">
                                <div>
                                    <small>Mulai dari</small>
                                    <strong>Rp500.000</strong>
                                </div>
                                <span className="preview-arrow">↗</span>
                            </div>
                        </div>
                        <div className="floating-tag tag-bottom">
                            <span>≋</span> Bandingkan sebelum pesan
                        </div>
                    </div>
                </section>
                <section id="katalog" className="catalog">
                    <div className="catalog-heading">
                        <div>
                            <span className="eyebrow">PILIHAN PENYEDIA</span>
                            <h2>Paket posting, lebih jelas.</h2>
                        </div>
                        <span className="result-count">{providers.length} penyedia ditemukan</span>
                    </div>
                    <form onSubmit={search} className="filters">
                        <label className="search-field">
                            <span>Cari penyedia</span>
                            <input
                                type="search"
                                placeholder="Ketik nama penyedia..."
                                maxLength={100}
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                            />
                        </label>
                        <label>
                            <span>Anggaran total paket</span>
                            <select value={budget} onChange={(event) => setBudget(event.target.value)}>
                                <option value="">Semua anggaran</option>
                                <option value="250000">Hingga Rp250.000</option>
                                <option value="500000">Hingga Rp500.000</option>
                                <option value="1000000">Hingga Rp1.000.000</option>
                            </select>
                        </label>
                        <label>
                            <span>Urutkan</span>
                            <select value={sort} onChange={(event) => setSort(event.target.value)}>
                                <option value="price">Harga paket terendah</option>
                                <option value="name">Nama A–Z</option>
                            </select>
                        </label>
                        <button type="submit">
                            Tampilkan <span aria-hidden="true">→</span>
                        </button>
                    </form>
                    {providers.length > 0 ? (
                        <div className="provider-grid">
                            {providers.map((provider, index) => (
                                <article className="provider-card" key={provider.id}>
                                    <div className="provider-heading">
                                        <span className={`provider-avatar avatar-${index % 3}`}>
                                            {provider.name.slice(0, 1)}
                                        </span>
                                        <span className="platform-badge">TikTok</span>
                                    </div>
                                    <h3>{provider.name}</h3>
                                    <p className="provider-description">{provider.description}</p>
                                    <div className="package-label">PAKET {provider.posts} POSTING</div>
                                    <div className="package-price">{rupiah(provider.price)}</div>
                                    <div className="unit-price">
                                        {rupiah(provider.price / provider.posts)} / posting
                                    </div>
                                    <div className="card-divider" />
                                    <a
                                        className="source-link"
                                        href={provider.source_url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                    >
                                        Lihat penawaran <span aria-hidden="true">↗</span>
                                    </a>
                                    <small className="checked-date">
                                        Harga dicatat{' '}
                                        {new Intl.DateTimeFormat('id-ID', {
                                            day: 'numeric',
                                            month: 'short',
                                            year: 'numeric',
                                            timeZone: 'UTC',
                                        }).format(new Date(`${provider.checked_on}T00:00:00Z`))}
                                    </small>
                                </article>
                            ))}
                        </div>
                    ) : (
                        <div className="empty-state">
                            <span aria-hidden="true">⌕</span>
                            <h3>Belum ada yang cocok.</h3>
                            <p>Coba nama lain atau naikkan anggaran paket.</p>
                            <Link href="/">Tampilkan semua penyedia →</Link>
                        </div>
                    )}
                    <aside className="catalog-note">
                        <span aria-hidden="true">ⓘ</span>
                        <p>
                            Harga dari halaman penawaran publik dan dapat berubah. Penyedia belum kami verifikasi.
                            Konfirmasikan rincian akun, materi video, dan ketentuan langsung sebelum membayar. Jumlah
                            posting tidak menjamin jumlah tayangan.
                        </p>
                    </aside>
                </section>
            </main>
            <footer>
                <Link href="/" className="brand footer-brand">
                    buzzer<span className="brand-dot">.</span>
                </Link>
                <p>Bikin keputusan dengan informasi yang jelas.</p>
                <span>Katalog independen · Indonesia</span>
            </footer>
        </div>
    );
}
