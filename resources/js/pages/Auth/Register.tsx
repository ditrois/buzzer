import { Link } from '@inertiajs/react';
import App, { ActionForm } from '../../components/App';
export default function Register() {
    return (
        <App>
            <section className="auth-layout">
                <div className="auth-copy">
                    <span className="eyebrow">MULAI DARI SINI</span>
                    <h1>
                        Satu akun.
                        <br />
                        Banyak peluang<span>✦</span>
                    </h1>
                    <p>Berkarya sebagai kreator atau temukan suara baru untuk brand-mu.</p>
                </div>
                <div className="panel auth-panel">
                    <h2>Buat akun gratis</h2>
                    <ActionForm action="/register" label="Buat akun →">
                        <label>
                            Saya ingin bergabung sebagai
                            <select name="role" defaultValue="creator">
                                <option value="creator">Kreator — buat konten dan dapatkan pendapatan</option>
                                <option value="brand">Brand — jalankan kampanye konten</option>
                            </select>
                        </label>
                        <label>
                            Nama lengkap / bisnis
                            <input name="name" required maxLength={100} autoComplete="name" />
                        </label>
                        <label>
                            Email
                            <input type="email" name="email" required autoComplete="username" />
                        </label>
                        <label>
                            Kata sandi
                            <input
                                type="password"
                                name="password"
                                required
                                minLength={10}
                                autoComplete="new-password"
                            />
                            <small>Minimal 10 karakter.</small>
                        </label>
                        <label>
                            Ulangi kata sandi
                            <input
                                type="password"
                                name="password_confirmation"
                                required
                                minLength={10}
                                autoComplete="new-password"
                            />
                        </label>
                    </ActionForm>
                    <p className="form-foot">
                        Sudah punya akun? <Link href="/login">Masuk</Link>
                    </p>
                </div>
            </section>
        </App>
    );
}
