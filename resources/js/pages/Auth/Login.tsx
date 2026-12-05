import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { Shared } from '../../types/app';
import App, { ActionForm } from '../../components/App';
export default function Login() {
    const demo = usePage<Shared>().props.demo === true;
    const [demoRole, setDemoRole] = useState('');
    return (
        <App>
            <section className="auth-layout">
                <div className="auth-copy">
                    <span className="eyebrow">WELCOME BACK</span>
                    <h1>
                        Lanjutkan
                        <br />
                        cerita kreatifmu<span>✦</span>
                    </h1>
                    <p>Kampanye, konten, dan pendapatanmu. Semuanya dalam satu ruang.</p>
                </div>
                <div className="panel auth-panel">
                    <h2>Masuk ke Buzzer</h2>
                    {demo && (
                        <div className="demo-accounts">
                            <p>Akun contoh lokal:</p>
                            <div>
                                {['creator', 'brand', 'admin'].map((role) => (
                                    <button type="button" key={role} onClick={() => setDemoRole(role)}>
                                        {role}
                                    </button>
                                ))}
                            </div>
                            <small>Pilih peran lalu klik Masuk. Semua transaksi hanya simulasi.</small>
                        </div>
                    )}
                    <p className="muted">Senang melihatmu kembali.</p>
                    <ActionForm action="/login" label="Masuk →">
                        <label>
                            Email
                            <input
                                type="email"
                                name="email"
                                key={demoRole + 'email'}
                                defaultValue={demoRole ? demoRole + '@buzzer.test' : ''}
                                autoComplete="username"
                                required
                            />
                        </label>
                        <label>
                            Kata sandi
                            <input
                                type="password"
                                name="password"
                                key={demoRole + 'password'}
                                defaultValue={demoRole ? 'DemoBuzzer12345!' : ''}
                                autoComplete="current-password"
                                required
                            />
                        </label>
                        <div className="row">
                            <label className="checkbox">
                                <input type="checkbox" name="remember" value="1" />
                                Ingat saya
                            </label>
                            <Link href="/forgot-password" className="text-link">
                                Lupa kata sandi?
                            </Link>
                        </div>
                    </ActionForm>
                    <p className="form-foot">
                        Belum punya akun? <Link href="/register">Daftar gratis ↗</Link>
                    </p>
                </div>
            </section>
        </App>
    );
}
