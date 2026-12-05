import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { Campaign, Shared } from '../types/app';
import { labels, money, number } from '../types/app';

export function Status({ value }: { value: string }) {
    return <span className={`badge badge-${value}`}>{labels[value] ?? value}</span>;
}
export function Errors({ errors }: { errors: Record<string, string> }) {
    return Object.keys(errors).length > 0 ? (
        <div className="alert alert-error" role="alert">
            {Object.entries(errors).map(([key, value]) => (
                <p key={key}>{value}</p>
            ))}
        </div>
    ) : null;
}
export function ActionForm({
    action,
    children,
    label = 'Simpan',
    className = '',
    reset = true,
}: {
    action: string;
    children: ReactNode;
    label?: string;
    className?: string;
    reset?: boolean;
}) {
    return (
        <Form action={action} method="post" className={`stack ${className}`} resetOnSuccess={reset}>
            {({ errors, processing }) => (
                <>
                    {children}
                    <Errors errors={errors} />
                    <button className="button" disabled={processing}>
                        {processing ? 'Memproses…' : label}
                    </button>
                </>
            )}
        </Form>
    );
}
export function Empty({ children }: { children: ReactNode }) {
    return (
        <div className="empty">
            <span>✦</span>
            <p>{children}</p>
        </div>
    );
}
export function Evidence({ id }: { id: number }) {
    return (
        <a href={`/evidence/${id}`} target="_blank" rel="noopener noreferrer" className="text-link">
            Buka bukti privat ↗
        </a>
    );
}
export function CampaignCard({ campaign: c, index = 0 }: { campaign: Campaign; index?: number }) {
    return (
        <Link href={`/campaigns/${c.id}`} className="campaign-card">
            <div className={`campaign-art art-${index % 4}`}>
                <span className="art-category">{c.category}</span>
                <div className="art-mark">
                    {c.brand_name.slice(0, 2).toUpperCase()}
                    <span>✦</span>
                </div>
                <span className="art-brand">{c.brand_name}</span>
            </div>
            <div className="campaign-body">
                <div className="row">
                    <span className="meta">{labels[c.platform]}</span>
                    <Status value={c.status} />
                </div>
                <h3>{c.title}</h3>
                <div className="rate">
                    {money(c.cpm)} <small>/ 1.000 views</small>
                </div>
                <div className="progress">
                    <span style={{ width: `${Math.min((c.spent / c.budget) * 100, 100)}%` }} />
                </div>
                <div className="row meta">
                    <span>Sisa {money(Math.max(0, c.budget - c.spent))}</span>
                    <span>→</span>
                </div>
            </div>
        </Link>
    );
}
export default function App({
    children,
    title,
    description,
    action,
}: {
    children: ReactNode;
    title?: string;
    description?: string;
    action?: ReactNode;
}) {
    const page = usePage<Shared>();
    const user = page.props.auth;
    const success = page.flash?.success;
    const demo = page.props.demo === true;
    const nav =
        user?.role === 'admin'
            ? [['/admin', 'Pusat admin']]
            : user
              ? [
                    ['/dashboard', 'Ringkasan'],
                    ['/campaigns', 'Kampanye'],
                    ...(user.role === 'creator'
                        ? [
                              ['/submissions', 'Konten saya'],
                              ['/accounts', 'Akun sosial'],
                          ]
                        : []),
                    ['/wallet', 'Dompet'],
                ]
              : [
                    ['/campaigns', 'Jelajahi kampanye'],
                    ['/#cara-kerja', 'Cara kerja'],
                    ['/#brand', 'Untuk brand'],
                ];
    return (
        <div className="app">
            {demo && (
                <div className="demo-banner">
                    DEMO LOKAL · Kampanye dan saldo contoh adalah simulasi. Jangan transfer uang nyata.{' '}
                    <Link href="/login">Coba akun demo ↗</Link>
                </div>
            )}
            <header className="topbar">
                <Link href={user ? '/dashboard' : '/'} className="logo">
                    <span>b</span>buzzer<em>✦</em>
                </Link>
                <nav>
                    {nav.map(([url, name]) => (
                        <Link className={page.url.split('?')[0] === url ? 'active' : ''} href={url} key={url}>
                            {name}
                        </Link>
                    ))}
                </nav>
                <div className="top-actions">
                    {user ? (
                        <>
                            <span className="user-chip">
                                <span>{user.name[0]}</span>
                                {user.name}
                                <small>{labels[user.role]}</small>
                            </span>
                            <Form action="/logout" method="post">
                                <button className="logout">Keluar ↗</button>
                            </Form>
                        </>
                    ) : (
                        <>
                            <Link href="/login" className="login-link">
                                Masuk
                            </Link>
                            <Link href="/register" className="button button-small">
                                Mulai sekarang ↗
                            </Link>
                        </>
                    )}
                </div>
            </header>
            <main className={title ? 'page' : 'landing'}>
                {typeof success === 'string' && (
                    <div className="alert alert-success" role="status">
                        ✓ {success}
                    </div>
                )}
                {title && (
                    <div className="page-heading">
                        <div>
                            <span className="eyebrow">
                                {user ? `WORKSPACE ${labels[user.role].toUpperCase()}` : 'BUZZER CAMPAIGNS'}
                            </span>
                            <h1>{title}</h1>
                            {description && <p>{description}</p>}
                        </div>
                        {action}
                    </div>
                )}
                {children}
            </main>
            <footer>
                <Link href="/" className="logo">
                    buzzer<em>✦</em>
                </Link>
                <p>Konten yang bernilai. Kolaborasi yang transparan.</p>
                <span>Indonesia · {number(1000)} views, satu peluang baru.</span>
            </footer>
        </div>
    );
}
