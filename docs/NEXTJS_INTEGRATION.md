# Integrasi Backend Go Balance Tracker ke NextJS Frontend

Panduan lengkap untuk tim frontend mengintegrasikan backend Go Balance Tracker API ke aplikasi NextJS.

## Daftar Isi

- [Setup Awal](#setup-awal)
- [Konfigurasi Environment](#konfigurasi-environment)
- [API Client Setup](#api-client-setup)
- [Contoh Implementasi](#contoh-implementasi)
- [Error Handling](#error-handling)
- [Best Practices](#best-practices)
- [Troubleshooting](#troubleshooting)

---

## Setup Awal

### 1. Install Dependencies

```bash
npm install axios zod
# atau gunakan fetch bawaan Next.js
```

**Rekomendasi:**
- **axios**: Client HTTP dengan interceptor support
- **zod**: Runtime schema validation untuk response

### 2. Verifikasi Backend Berjalan

**Development:** Backend sudah running locally:

```bash
# Di terminal terpisah, jalankan backend
go run ./cmd/server
# Backend akan berjalan di http://localhost:8080
```

Cek kesehatan backend:

```bash
curl http://localhost:8080/healthz
# Output: {"status":"ok"}

curl http://localhost:8080/readyz
# Output: {"status":"ready"}
```

**Production:** Backend sudah di-deploy di Fly.io:

```bash
# Cek production endpoint
curl https://go-balance-tracker-be.fly.dev/healthz
# Output: {"status":"ok"}

curl https://go-balance-tracker-be.fly.dev/readyz
# Output: {"status":"ready"}
```

---

## Konfigurasi Environment

### `.env.local` untuk Development

```env
# Backend URL
NEXT_PUBLIC_API_URL=http://localhost:8080

# Request timeout (ms)
NEXT_PUBLIC_API_TIMEOUT=10000
```

### `.env.production` untuk Production

```env
# Backend URL - Production
NEXT_PUBLIC_API_URL=https://go-balance-tracker-be.fly.dev

# Request timeout (ms)
NEXT_PUBLIC_API_TIMEOUT=10000
```

**PENTING:** Gunakan `NEXT_PUBLIC_` prefix hanya untuk variabel yang aman di-expose ke browser. Untuk production, gunakan environment variables dari Vercel, Next.js deployment platform, atau cloud provider lainnya.

---

## API Client Setup

### Opsi 1: Menggunakan Axios (Recommended)

**`lib/api-client.ts`**

```typescript
import axios, { AxiosInstance, AxiosError } from 'axios';

const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const API_TIMEOUT = parseInt(process.env.NEXT_PUBLIC_API_TIMEOUT || '10000', 10);

export const apiClient: AxiosInstance = axios.create({
  baseURL: API_URL,
  timeout: API_TIMEOUT,
  headers: {
    'Content-Type': 'application/json',
    'Accept': 'application/json',
  },
});

// Interceptor untuk request
apiClient.interceptors.request.use((config) => {
  // Tambah auth token jika sudah ada
  const token = localStorage.getItem('auth_token');
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// Interceptor untuk response error
apiClient.interceptors.response.use(
  (response) => response,
  (error: AxiosError) => {
    if (error.response?.status === 401) {
      // Handle unauthorized - redirect ke login
      localStorage.removeItem('auth_token');
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

export default apiClient;
```

### Opsi 2: Menggunakan Fetch Native

**`lib/api-client.ts`**

```typescript
const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';
const API_TIMEOUT = parseInt(process.env.NEXT_PUBLIC_API_TIMEOUT || '10000', 10);

class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    public detail: string,
    public errors?: Array<{ field: string; reason: string }>
  ) {
    super(detail);
  }
}

async function handleResponse(response: Response) {
  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new ApiError(
      response.status,
      errorData.code || 'unknown_error',
      errorData.detail || 'An error occurred',
      errorData.errors
    );
  }
  return response;
}

export const apiClient = {
  async request<T>(
    method: string,
    path: string,
    body?: object
  ): Promise<T> {
    const signal = AbortSignal.timeout(API_TIMEOUT);
    
    const options: RequestInit = {
      method,
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json',
      },
      signal,
    };

    // Tambah auth token jika ada
    const token = localStorage.getItem('auth_token');
    if (token) {
      options.headers = {
        ...options.headers,
        Authorization: `Bearer ${token}`,
      };
    }

    if (body) {
      options.body = JSON.stringify(body);
    }

    const response = await fetch(`${API_URL}${path}`, options);
    await handleResponse(response);
    return response.json();
  },

  get<T>(path: string) {
    return this.request<T>('GET', path);
  },

  post<T>(path: string, body: object) {
    return this.request<T>('POST', path, body);
  },

  put<T>(path: string, body: object) {
    return this.request<T>('PUT', path, body);
  },

  delete<T>(path: string) {
    return this.request<T>('DELETE', path);
  },
};
```

### Type Definitions

**`types/transaction.ts`**

```typescript
import { z } from 'zod';

export type TransactionType = 'INCOME' | 'EXPENSE';

export const TransactionSchema = z.object({
  id: z.string(),
  type: z.enum(['INCOME', 'EXPENSE']),
  amount: z.string(), // Format: desimal, e.g., "125000.50"
  category: z.string(),
  description: z.string().nullable(),
  date: z.string().datetime(),
  created_at: z.string().datetime(),
  updated_at: z.string().datetime(),
});

export type Transaction = z.infer<typeof TransactionSchema>;

export const CreateTransactionSchema = z.object({
  type: z.enum(['INCOME', 'EXPENSE']),
  amount: z.string(), // Harus > 0, format: "125000.50"
  category: z.string().min(1),
  description: z.string().nullable().optional(),
  date: z.string().datetime().optional(), // Default: server time
});

export type CreateTransactionRequest = z.infer<typeof CreateTransactionSchema>;

export const UpdateTransactionSchema = z.object({
  type: z.enum(['INCOME', 'EXPENSE']),
  amount: z.string(),
  category: z.string().min(1),
  description: z.string().nullable(),
  date: z.string().datetime(),
});

export type UpdateTransactionRequest = z.infer<typeof UpdateTransactionSchema>;

export const TransactionPageSchema = z.object({
  items: z.array(TransactionSchema),
  next_cursor: z.string().optional(),
  has_more: z.boolean(),
});

export type TransactionPage = z.infer<typeof TransactionPageSchema>;
```

---

## Contoh Implementasi

### React Hook untuk Transaksi

**`hooks/useTransactions.ts`**

```typescript
'use client';

import { useState, useCallback } from 'react';
import apiClient from '@/lib/api-client';
import {
  Transaction,
  TransactionPage,
  CreateTransactionRequest,
  UpdateTransactionRequest,
} from '@/types/transaction';

export function useTransactions() {
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [cursor, setCursor] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState(false);

  // List transaksi dengan pagination
  const listTransactions = useCallback(
    async (
      userId: string,
      type?: 'INCOME' | 'EXPENSE',
      limit: number = 20,
      nextCursor?: string
    ) => {
      setLoading(true);
      setError(null);
      try {
        const params = new URLSearchParams();
        
        if (type) params.append('type', type);
        params.append('limit', limit.toString());
        if (nextCursor) params.append('cursor', nextCursor);

        const response = await apiClient.get<TransactionPage>(
          `/v1/transactions?${params.toString()}`
        );

        setTransactions(response.items);
        setCursor(response.next_cursor || null);
        setHasMore(response.has_more);
        return response;
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to load transactions';
        setError(message);
        throw err;
      } finally {
        setLoading(false);
      }
    },
    []
  );

  // Ambil detail transaksi
  const getTransaction = useCallback(async (id: string) => {
    setLoading(true);
    setError(null);
    try {
      return await apiClient.get<Transaction>(`/v1/transactions/${id}`);
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to load transaction';
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  // Buat transaksi
  const createTransaction = useCallback(
    async (data: CreateTransactionRequest) => {
      setLoading(true);
      setError(null);
      try {
        const created = await apiClient.post<Transaction>(
          '/v1/transactions',
          data
        );
        setTransactions((prev) => [created, ...prev]);
        return created;
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to create transaction';
        setError(message);
        throw err;
      } finally {
        setLoading(false);
      }
    },
    []
  );

  // Update transaksi
  const updateTransaction = useCallback(
    async (id: string, data: UpdateTransactionRequest) => {
      setLoading(true);
      setError(null);
      try {
        const updated = await apiClient.put<Transaction>(
          `/v1/transactions/${id}`,
          data
        );
        setTransactions((prev) =>
          prev.map((tx) => (tx.id === id ? updated : tx))
        );
        return updated;
      } catch (err) {
        const message = err instanceof Error ? err.message : 'Failed to update transaction';
        setError(message);
        throw err;
      } finally {
        setLoading(false);
      }
    },
    []
  );

  // Hapus transaksi
  const deleteTransaction = useCallback(async (id: string) => {
    setLoading(true);
    setError(null);
    try {
      await apiClient.delete(`/v1/transactions/${id}`);
      setTransactions((prev) => prev.filter((tx) => tx.id !== id));
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to delete transaction';
      setError(message);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    transactions,
    loading,
    error,
    cursor,
    hasMore,
    listTransactions,
    getTransaction,
    createTransaction,
    updateTransaction,
    deleteTransaction,
  };
}
```

### Komponen UI - Form Tambah Transaksi

**`components/TransactionForm.tsx`**

```typescript
'use client';

import { useState } from 'react';
import { useTransactions } from '@/hooks/useTransactions';
import { CreateTransactionRequest } from '@/types/transaction';

export function TransactionForm() {
  const { createTransaction, loading, error } = useTransactions();
  const [formData, setFormData] = useState<CreateTransactionRequest>({
    type: 'EXPENSE',
    amount: '',
    category: '',
    description: '',
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      // Validasi amount: harus positif, format desimal
      const amount = parseFloat(formData.amount);
      if (isNaN(amount) || amount <= 0) {
        alert('Amount harus lebih besar dari 0');
        return;
      }

      await createTransaction({
        ...formData,
        amount: amount.toFixed(2), // Format: "125000.50"
      });

      // Reset form
      setFormData({
        type: 'EXPENSE',
        amount: '',
        category: '',
        description: '',
      });

      alert('Transaksi berhasil dibuat');
    } catch (err) {
      console.error('Error:', err);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      {error && <div className="text-red-600">{error}</div>}

      <div>
        <label htmlFor="type">Tipe</label>
        <select
          id="type"
          value={formData.type}
          onChange={(e) =>
            setFormData({ ...formData, type: e.target.value as any })
          }
        >
          <option value="EXPENSE">Pengeluaran</option>
          <option value="INCOME">Pemasukan</option>
        </select>
      </div>

      <div>
        <label htmlFor="amount">Jumlah</label>
        <input
          id="amount"
          type="number"
          step="0.01"
          min="0"
          placeholder="125000.50"
          value={formData.amount}
          onChange={(e) =>
            setFormData({ ...formData, amount: e.target.value })
          }
          required
        />
      </div>

      <div>
        <label htmlFor="category">Kategori</label>
        <input
          id="category"
          type="text"
          placeholder="Food, Transport, etc"
          value={formData.category}
          onChange={(e) =>
            setFormData({ ...formData, category: e.target.value })
          }
          required
        />
      </div>

      <div>
        <label htmlFor="description">Deskripsi (opsional)</label>
        <textarea
          id="description"
          placeholder="Catatan tambahan"
          value={formData.description || ''}
          onChange={(e) =>
            setFormData({ ...formData, description: e.target.value })
          }
        />
      </div>

      <button type="submit" disabled={loading}>
        {loading ? 'Menyimpan...' : 'Tambah Transaksi'}
      </button>
    </form>
  );
}
```

### Komponen UI - List Transaksi

**`components/TransactionList.tsx`**

```typescript
'use client';

import { useEffect } from 'react';
import { useTransactions } from '@/hooks/useTransactions';
import { formatCurrency, formatDate } from '@/lib/utils';

export function TransactionList({ userId }: { userId: string }) {
  const {
    transactions,
    loading,
    error,
    hasMore,
    cursor,
    listTransactions,
    deleteTransaction,
  } = useTransactions();

  useEffect(() => {
    listTransactions(userId);
  }, [userId, listTransactions]);

  const handleLoadMore = () => {
    if (cursor) {
      listTransactions(userId, undefined, 20, cursor);
    }
  };

  const handleDelete = async (id: string) => {
    if (confirm('Yakin ingin menghapus transaksi ini?')) {
      await deleteTransaction(id);
    }
  };

  if (loading && transactions.length === 0) {
    return <div>Loading...</div>;
  }

  if (error) {
    return <div className="text-red-600">{error}</div>;
  }

  return (
    <div>
      <table className="min-w-full border">
        <thead>
          <tr>
            <th>Tanggal</th>
            <th>Tipe</th>
            <th>Kategori</th>
            <th>Jumlah</th>
            <th>Deskripsi</th>
            <th>Aksi</th>
          </tr>
        </thead>
        <tbody>
          {transactions.map((tx) => (
            <tr key={tx.id}>
              <td>{formatDate(tx.date)}</td>
              <td>{tx.type}</td>
              <td>{tx.category}</td>
              <td className={tx.type === 'INCOME' ? 'text-green-600' : 'text-red-600'}>
                {formatCurrency(tx.amount)}
              </td>
              <td>{tx.description}</td>
              <td>
                <button
                  onClick={() => handleDelete(tx.id)}
                  className="text-red-600 hover:underline"
                >
                  Hapus
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {hasMore && (
        <button onClick={handleLoadMore} className="mt-4">
          Muat Lebih Banyak
        </button>
      )}
    </div>
  );
}
```

### Utility Functions

**`lib/utils.ts`**

```typescript
export function formatCurrency(amount: string): string {
  const num = parseFloat(amount);
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 2,
  }).format(num);
}

export function formatDate(date: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(date));
}

export function validateAmount(amount: string): boolean {
  const regex = /^(0|[1-9][0-9]{0,12})(\.[0-9]{1,2})?$/;
  return regex.test(amount);
}
```

---

## Error Handling

Backend mengirimkan error dalam format RFC 9457 (`application/problem+json`):

```json
{
  "type": "about:blank",
  "title": "Validation Failed",
  "status": 422,
  "detail": "One or more fields are invalid.",
  "code": "validation_error",
  "errors": [
    {
      "field": "amount",
      "reason": "must be greater than zero and match DECIMAL(15,2), for example 125000.50"
    }
  ]
}
```

### Error Handling Hook

**`hooks/useApiError.ts`**

```typescript
'use client';

import { AxiosError } from 'axios';

interface ApiErrorResponse {
  type: string;
  title: string;
  status: number;
  detail: string;
  code: string;
  errors?: Array<{
    field: string;
    reason: string;
  }>;
}

export function useApiError() {
  const getErrorMessage = (error: unknown): string => {
    if (!error) return 'An unknown error occurred';

    if (error instanceof AxiosError) {
      const data = error.response?.data as ApiErrorResponse;
      
      if (data?.errors && data.errors.length > 0) {
        // Validasi error: tampilkan field + reason
        return data.errors
          .map((e) => `${e.field}: ${e.reason}`)
          .join(', ');
      }

      return data?.detail || error.message;
    }

    return error instanceof Error ? error.message : String(error);
  };

  const isValidationError = (error: unknown): boolean => {
    if (error instanceof AxiosError) {
      return error.response?.status === 422;
    }
    return false;
  };

  const getFieldErrors = (
    error: unknown
  ): Record<string, string> | null => {
    if (error instanceof AxiosError) {
      const data = error.response?.data as ApiErrorResponse;
      if (data?.errors) {
        return Object.fromEntries(
          data.errors.map((e) => [e.field, e.reason])
        );
      }
    }
    return null;
  };

  return { getErrorMessage, isValidationError, getFieldErrors };
}
```

---

## Best Practices

### 1. **Format Amount sebagai String**

ALWAYS kirim dan terima amount sebagai string untuk menjaga presisi desimal:

```typescript
// ✅ BENAR
const amount = "125000.50";

// ❌ SALAH - precision loss
const amount = 125000.50;
```

### 2. **Gunakan Cursor Pagination**

Jangan gunakan offset-based pagination untuk dataset besar:

```typescript
// ✅ BENAR - cursor pagination
const response = await apiClient.get(
  `/v1/transactions?limit=20&cursor=${nextCursor}`
);

// ❌ KURANG IDEAL - offset pagination
// Server tidak mendukung offset
```

### 3. **Validasi Client-Side Sebelum Submit**

```typescript
function validateAmount(amount: string): boolean {
  const regex = /^(0|[1-9][0-9]{0,12})(\.[0-9]{1,2})?$/;
  return regex.test(amount) && parseFloat(amount) > 0;
}
```

### 4. **Handle Null Description**

Description boleh `null` di response dan bisa dikirim sebagai `null` saat update:

```typescript
// Update: menghapus description
await apiClient.put(`/v1/transactions/${id}`, {
  type: 'EXPENSE',
  amount: '100000.00',
  category: 'Food',
  description: null, // Hapus deskripsi
  date: '2026-12-14T08:30:00Z',
});
```

### 5. **Timezone Awareness**

API menerima dan mengembalikan datetime dalam ISO 8601 UTC format (`Z`):

```typescript
// ✅ BENAR
const date = new Date().toISOString(); // "2026-12-14T14:30:00.000Z"

// Server akan menyimpan dalam UTC
```

---

## Troubleshooting

### "CORS Error" di Browser Console

**Penyebab:** Backend belum mengonfigurasi CORS headers.

**Solusi:**
1. Pastikan backend mengirimkan header CORS yang benar
2. Di development, coba gunakan CORS proxy:

```env
NEXT_PUBLIC_API_URL=http://localhost:3001/api/proxy
```

Atau buat Next.js API route proxy:

**`pages/api/transactions.ts`**

```typescript
import { NextRequest, NextResponse } from 'next/server';

export async function GET(request: NextRequest) {
  const response = await fetch(
    `http://localhost:8080${request.nextUrl.pathname}${request.nextUrl.search}`,
    {
      headers: {
        'Accept': 'application/json',
      },
    }
  );
  return NextResponse.json(await response.json(), {
    status: response.status,
  });
}

export async function POST(request: NextRequest) {
  const body = await request.json();
  const response = await fetch(
    `http://localhost:8080${request.nextUrl.pathname}`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json',
      },
      body: JSON.stringify(body),
    }
  );
  return NextResponse.json(await response.json(), {
    status: response.status,
  });
}
```

### "404 Not Found" untuk Transaksi yang Baru Dibuat

**Penyebab:** Transaction ID menggunakan format ULID yang berbeda dari yang diharapkan.

**Solusi:** Gunakan ID yang dikembalikan dari response `POST /v1/transactions`:

```typescript
const response = await apiClient.post('/v1/transactions', {
  type: 'EXPENSE',
  amount: '125000.50',
  category: 'Food',
  description: 'Lunch',
});

console.log(response.id); // Gunakan ini untuk operasi selanjutnya
```

### "422 Validation Error" saat Update

**Penyebab:** Ada field required yang tidak dikirim atau format tidak valid.

**Solusi:** Kirim semua field required saat update:

```typescript
// ✅ BENAR - kirim semua field required
await apiClient.put(`/v1/transactions/${id}`, {
  type: 'INCOME',
  amount: '150000.00',
  category: 'Salary',
  description: null,
  date: '2026-12-14T09:00:00Z',
});

// ❌ SALAH - ada field yang hilang
await apiClient.put(`/v1/transactions/${id}`, {
  amount: '150000.00',
  // Field lain hilang!
});
```

### Koneksi Timeout

**Penyebab:** Backend lambat atau server tidak menjawab.

**Solusi:**
1. Cek backend sedang berjalan: `curl http://localhost:8080/healthz`
2. Cek network connectivity
3. Increase timeout di `.env.local`:

```env
NEXT_PUBLIC_API_TIMEOUT=30000
```

---

## Referensi Lebih Lanjut

- **OpenAPI Docs (Development):** Buka `http://localhost:8080/docs` saat backend berjalan locally
- **OpenAPI Docs (Production):** Buka `https://go-balance-tracker-be.fly.dev/docs` untuk production API
- **Backend Status:** 
  - Production: https://go-balance-tracker-be.fly.dev/readyz
  - Production Health: https://go-balance-tracker-be.fly.dev/healthz
- **Backend Repository:** https://github.com/yogawan/go-balance-tracker-be
- **Backend README:** Lihat `README.md` di repository backend
- **Migration Guide:** Lihat `MIGRATION_GUIDE.md` untuk perubahan API terbaru
