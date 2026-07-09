import { getIdToken } from "./auth";

const PUBLIC_API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

// Server components render inside the frontend container, where the
// browser-facing URL (localhost:8080) does not reach the backend. Compose
// sets API_URL_INTERNAL to the backend service's network address; the
// browser keeps using the public URL.
const API_URL =
  typeof window === "undefined"
    ? process.env.API_URL_INTERNAL ?? PUBLIC_API_URL
    : PUBLIC_API_URL;

export class APIError extends Error {
  constructor(
    public readonly code: string,
    message: string,
    public readonly status: number,
  ) {
    super(message);
    this.name = "APIError";
  }
}

interface ErrorResponse {
  error: { code: string; message: string };
}

async function fetchAPI<T>(
  path: string,
  options: RequestInit = {},
  authenticated = false,
): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string>),
  };

  if (authenticated) {
    const token = await getIdToken();
    if (token) {
      headers["Authorization"] = `Bearer ${token}`;
    }
  }

  // Storefront data (stock, prices, featured flags) must reflect the live DB.
  // A bare server-side fetch would land in Next's persistent Data Cache and
  // replay stale product data across renders, so opt every API call out of
  // caching. Callers can still override via options.
  const res = await fetch(`${API_URL}${path}`, { cache: "no-store", ...options, headers });

  if (!res.ok) {
    let code = "UNKNOWN_ERROR";
    let message = `HTTP ${res.status}`;
    try {
      const body: ErrorResponse = await res.json();
      code = body.error.code;
      message = body.error.message;
    } catch {}
    throw new APIError(code, message, res.status);
  }

  return res.json() as Promise<T>;
}

// ── Types ──────────────────────────────────────────────────────────────────

export type RoastLevel = "light" | "medium" | "dark";

export interface Product {
  id: string;
  name: string;
  slug: string;
  origin: string;
  roast_level: RoastLevel;
  description?: string;
  price_cents: number;
  stock_quantity: number;
  image_url?: string;
  is_featured: boolean;
  deleted_at?: string;
  created_at: string;
  updated_at: string;
}

export interface ListProductsResponse {
  data: Product[];
  next_cursor?: string;
}

export interface CreateProductPayload {
  name: string;
  slug: string;
  origin: string;
  roast_level: RoastLevel;
  description?: string;
  price_cents: number;
  stock_quantity: number;
  is_featured?: boolean;
}

export interface UpdateProductPayload extends Partial<CreateProductPayload> {
  image_url?: string;
}

// ── Public API ─────────────────────────────────────────────────────────────

export async function listProducts(params?: {
  cursor?: string;
  limit?: number;
  roast_level?: RoastLevel;
}): Promise<ListProductsResponse> {
  const qs = new URLSearchParams();
  if (params?.cursor) qs.set("cursor", params.cursor);
  if (params?.limit) qs.set("limit", String(params.limit));
  if (params?.roast_level) qs.set("roast_level", params.roast_level);
  const query = qs.toString() ? `?${qs.toString()}` : "";
  return fetchAPI<ListProductsResponse>(`/products${query}`);
}

export async function getProduct(idOrSlug: string): Promise<Product> {
  return fetchAPI<Product>(`/products/${idOrSlug}`);
}

// ── Orders (authenticated) ─────────────────────────────────────────────────

export interface OrderItem {
  product_id: string;
  quantity: number;
  unit_price_cents: number;
  line_total_cents: number;
}

export interface Order {
  id: string;
  items: OrderItem[];
  total_cents: number;
  status: string;
  created_at: string;
}

export interface CreateOrderPayload {
  items: { product_id: string; quantity: number }[];
}

/**
 * Places an order exactly once per idempotency key: double-clicks and retries
 * that resend the same key return the already-created order instead of
 * purchasing again. Generate one key per purchase intent (crypto.randomUUID())
 * and reuse it across retries of that same intent.
 */
export async function createOrder(
  payload: CreateOrderPayload,
  idempotencyKey: string,
): Promise<Order> {
  return fetchAPI<Order>(
    "/orders",
    {
      method: "POST",
      headers: { "Idempotency-Key": idempotencyKey },
      body: JSON.stringify(payload),
    },
    true,
  );
}

// ── Admin API (authenticated) ──────────────────────────────────────────────

export async function createProduct(
  payload: CreateProductPayload,
): Promise<Product> {
  return fetchAPI<Product>("/products", { method: "POST", body: JSON.stringify(payload) }, true);
}

export async function updateProduct(
  id: string,
  payload: UpdateProductPayload,
): Promise<Product> {
  return fetchAPI<Product>(`/products/${id}`, { method: "PUT", body: JSON.stringify(payload) }, true);
}

export async function deleteProduct(id: string): Promise<void> {
  await fetchAPI<void>(`/products/${id}`, { method: "DELETE" }, true);
}

export async function getUploadURL(
  id: string,
  contentType: "image/jpeg" | "image/png",
): Promise<{ upload_url: string; image_url: string }> {
  return fetchAPI<{ upload_url: string; image_url: string }>(
    `/products/${id}/image`,
    { method: "POST", body: JSON.stringify({ content_type: contentType }) },
    true,
  );
}

// ── Helpers ────────────────────────────────────────────────────────────────

export function formatPrice(cents: number): string {
  return new Intl.NumberFormat("en-US", {
    style: "currency",
    currency: "USD",
  }).format(cents / 100);
}
