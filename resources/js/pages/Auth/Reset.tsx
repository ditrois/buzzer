import App, { ActionForm } from '../../components/App';
export default function Reset({ token, email }: { token: string; email: string }) {
    return (
        <App title="Buat kata sandi baru">
            <div className="panel narrow">
                <ActionForm action="/reset-password" label="Simpan kata sandi">
                    <input type="hidden" name="token" value={token} />
                    <label>
                        Email
                        <input name="email" type="email" defaultValue={email} readOnly autoComplete="username" />
                    </label>
                    <label>
                        Kata sandi baru
                        <input type="password" name="password" minLength={10} required autoComplete="new-password" />
                    </label>
                    <label>
                        Ulangi kata sandi
                        <input
                            type="password"
                            name="password_confirmation"
                            minLength={10}
                            required
                            autoComplete="new-password"
                        />
                    </label>
                </ActionForm>
            </div>
        </App>
    );
}
