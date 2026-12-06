export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    avatar_path: string | null;
    created_at: string;
    updated_at: string;
}

export interface Organization {
    id: number;
    name: string | null;
    address: string | null;
    city: string | null;
    zip_code: string | null;
    logo_path: string | null;
    signature_path: string | null;
    stamp_path: string | null;
    profession: string | null;
    ice: string | null;
    fiscal_id: string | null;
    cnss: string | null;
    patente: string | null;
    phone: string | null;
    email: string | null;
    ein: string | null;
    formed_on: string | null;
    wyoming_filing_id: string | null;
    state: string | null;
    fiscal_year_end: string | null;
    agent_name: string | null;
    agent_renews_on: string | null;
    agent_address: string | null;
    owner_name: string | null;
    owner_country: string | null;
    owner_tax_id: string | null;
    owner_tin: string | null;
    owner_address: string | null;
}
