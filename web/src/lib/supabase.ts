import { createClient } from "@supabase/supabase-js";

// Local Supabase (dev). Publishable key is safe for the browser (SEC-002).
// Override via VITE_SUPABASE_URL / VITE_SUPABASE_PUBLISHABLE_KEY.
const url = import.meta.env.VITE_SUPABASE_URL ?? "http://127.0.0.1:54321";
const key = import.meta.env.VITE_SUPABASE_PUBLISHABLE_KEY ?? "sb_publishable_ACJWlzQHlZjBrEguHvfOxg_3BJgxAaH";

export const supabase = createClient(url, key, {
  auth: { persistSession: true, autoRefreshToken: true, detectSessionInUrl: true },
});