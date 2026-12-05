export type User = { id: number; name: string; email: string; role: 'creator' | 'brand' | 'admin'; balance: number };
export type Campaign = {
    id: number;
    brand_id: number;
    title: string;
    brand_name: string;
    category: string;
    platform: string;
    brief: string;
    asset_url: string;
    hashtags: string;
    cpm: number;
    budget: number;
    spent: number;
    min_views: number;
    max_per_video: number;
    status: string;
    end_date: string;
    review_note: string;
};
export type Account = {
    id: number;
    user_id: number;
    platform: string;
    handle: string;
    profile_url: string;
    evidence_id: number;
    status: string;
    note: string;
};
export type Submission = {
    id: number;
    campaign_id: number;
    user_id: number;
    post_url: string;
    approved_views: number;
    paid_amount: number;
    campaign?: Campaign;
};
export type Claim = {
    id: number;
    submission_id: number;
    campaign_id: number;
    user_id: number;
    total_views: number;
    verified_views: number;
    paid_amount: number;
    evidence_id: number;
    status: string;
    note: string;
    campaign?: Campaign;
    submission?: Submission;
};
export type Ledger = { id: number; amount: number; description: string; created_at: string };
export type Deposit = {
    id: number;
    user_id: number;
    amount: number;
    evidence_id: number;
    status: string;
    reference: string | null;
    note: string;
};
export type Withdrawal = {
    id: number;
    user_id: number;
    amount: number;
    preview: string;
    status: string;
    reference: string | null;
    note: string;
};
export type Bank = { bank_name: string; account_number: string; account_holder: string };
export type Shared = { auth: User | null; [key: string]: unknown };
export const money = (n: number) =>
    new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(n);
export const number = (n: number) => new Intl.NumberFormat('id-ID').format(n);
export const labels: Record<string, string> = {
    creator: 'Kreator',
    brand: 'Brand',
    admin: 'Admin',
    draft: 'Draft',
    review: 'Menunggu review',
    active: 'Aktif',
    paused: 'Dijeda',
    closed: 'Ditutup',
    rejected: 'Ditolak',
    pending: 'Menunggu',
    verified: 'Terverifikasi',
    approved: 'Disetujui',
    paid: 'Ditransfer',
    tiktok: 'TikTok',
    instagram: 'Instagram',
    threads: 'Threads',
};
