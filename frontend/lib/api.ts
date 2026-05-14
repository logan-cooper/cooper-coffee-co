import { getIdToken } from "./auth";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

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

  const res = await fetch(`${API_URL}${path}`, { ...options, headers });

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
