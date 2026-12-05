import App, { ActionForm } from '../../components/App';
export default function Forgot() {
    return (
        <App title="Lupa kata sandi" description="Masukkan email akunmu untuk menerima tautan pemulihan.">
            <div className="panel narrow">
                <ActionForm action="/forgot-password" label="Kirim tautan reset">
                    <label>
                        Email
                        <input name="email" type="email" required autoComplete="email" />
                    </label>
                </ActionForm>
            </div>
        </App>
    );
}
