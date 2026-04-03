# API Testing Guide

Base URL: `http://localhost:8085`

> Replace `<TOKEN>` placeholders with actual tokens from login responses.

---

## 1. Health Check

### 1.1 Basic Health
```bash
curl --location 'http://localhost:8085/public/health'
```

### 1.2 Readiness Check
```bash
curl --location 'http://localhost:8085/public/health/ready'
```

---

## 2. Authentication

### 2.1 Register
```bash
curl --location 'http://localhost:8085/api/v1/auth/register' \
--header 'Content-Type: application/json' \
--data '{
    "email": "viewer@example.com",
    "password": "Viewer@123!",
    "first_name": "John",
    "last_name": "Doe"
}'
```

### 2.2 Login
```bash
curl --location 'http://localhost:8085/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data '{
    "email": "admin@finance.com",
    "password": "Admin@123!"
}'
```

### 2.3 Refresh Token
```bash
curl --location 'http://localhost:8085/api/v1/auth/refresh' \
--header 'Content-Type: application/json' \
--data '{
    "refresh_token": "<TOKEN>"
}'
```

### 2.4 Logout
```bash
curl --location 'http://localhost:8085/api/v1/auth/logout' \
--header 'Content-Type: application/json' \
--data '{
    "refresh_token": "<TOKEN>"
}'
```

### 2.5 Change Password (Requires Auth)
```bash
curl --location 'http://localhost:8085/api/v1/auth/change-password' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "old_password": "Admin@123!",
    "new_password": "NewSecure@456!"
}'
```
> Password requires: min 8 chars, 1 uppercase, 1 lowercase, 1 digit, 1 special character.
> After changing, all sessions are revoked — login again.

---

## 3. Users (Admin token required unless noted)

### 3.1 List Users (Admin only)
```bash
curl --location 'http://localhost:8085/api/v1/users?page=1&per_page=10&status=ACTIVE&role=viewer&search=john' \
--header 'Authorization: Bearer <TOKEN>'
```
| Param | Type | Required | Description |
|---|---|---|---|
| `page` | int | No | default: 1 |
| `per_page` | int | No | default: 20, max: 100 |
| `status` | string | No | `ACTIVE` or `INACTIVE` |
| `role` | string | No | `admin`, `analyst`, `viewer` |
| `search` | string | No | Search email, first_name, last_name |

### 3.2 Create User (Admin only)
```bash
curl --location 'http://localhost:8085/api/v1/users' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "email": "analyst@example.com",
    "password": "Analyst@123!",
    "first_name": "Jane",
    "last_name": "Smith",
    "role": "analyst"
}'
```

### 3.3 Get User by ID (Admin or Self)
```bash
curl --location 'http://localhost:8085/api/v1/users/<user_id>' \
--header 'Authorization: Bearer <TOKEN>'
```

### 3.4 Update User (Admin or Self)
```bash
curl --location --request PUT 'http://localhost:8085/api/v1/users/<user_id>' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "first_name": "Jonathan",
    "last_name": "Doe",
    "email": "newemail@example.com"
}'
```

### 3.5 Update User Status (Admin only)
```bash
curl --location --request PATCH 'http://localhost:8085/api/v1/users/<user_id>/status' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "status": "INACTIVE"
}'
```

### 3.6 Update User Role (Admin only)
```bash
curl --location --request PATCH 'http://localhost:8085/api/v1/users/<user_id>/role' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "role": "analyst"
}'
```

---

## 4. Financial Records

### 4.1 Create Record (Admin only)
```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "amount": 50000.00,
    "type": "income",
    "category": "salary",
    "date": "2025-01-15",
    "description": "January salary payment",
    "tags": ["monthly", "recurring"]
}'
```
| Field | Type | Required | Rules |
|---|---|---|---|
| `amount` | float | Yes | > 0 |
| `type` | string | Yes | `income` or `expense` |
| `category` | string | Yes | `salary`, `investment`, `freelance`, `business`, `rental`, `food`, `transport`, `utilities`, `entertainment`, `healthcare`, `education`, `shopping`, `travel`, `insurance`, `tax`, `subscription`, `miscellaneous` |
| `date` | string | Yes | `YYYY-MM-DD` |
| `description` | string | No | max 500 chars |
| `tags` | []string | No | max 10 tags, each max 50 chars |

### 4.2 List Records (Analyst, Admin)
```bash
curl --location 'http://localhost:8085/api/v1/records?page=1&per_page=20&type=expense&category=food&date_from=2025-01-01&date_to=2025-01-31&search=pizza&sort_by=amount&sort_dir=desc' \
--header 'Authorization: Bearer <TOKEN>'
```
| Param | Type | Required | Description |
|---|---|---|---|
| `page` | int | No | default: 1 |
| `per_page` | int | No | default: 20, max: 100 |
| `type` | string | No | `income` or `expense` |
| `category` | string | No | any valid category |
| `date_from` | string | No | `YYYY-MM-DD` |
| `date_to` | string | No | `YYYY-MM-DD` |
| `search` | string | No | full-text search on category + description |
| `sort_by` | string | No | `date`, `amount`, `created_at` |
| `sort_dir` | string | No | `asc` or `desc` |

### 4.3 Get Record by ID (Analyst, Admin)
```bash
curl --location 'http://localhost:8085/api/v1/records/<record_id>' \
--header 'Authorization: Bearer <TOKEN>'
```

### 4.4 Update Record (Admin only)
```bash
curl --location --request PUT 'http://localhost:8085/api/v1/records/<record_id>' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "amount": 55000.00,
    "type": "income",
    "category": "salary",
    "date": "2025-01-16",
    "description": "January salary - revised",
    "tags": ["monthly", "recurring", "revised"]
}'
```

### 4.5 Delete Record — Soft Delete (Admin only)
```bash
curl --location --request DELETE 'http://localhost:8085/api/v1/records/<record_id>' \
--header 'Authorization: Bearer <TOKEN>'
```

---

## 5. Dashboard

### 5.1 Summary (All roles)
```bash
curl --location 'http://localhost:8085/api/v1/dashboard/summary' \
--header 'Authorization: Bearer <TOKEN>'
```

### 5.2 Monthly Trends (Analyst, Admin)
```bash
curl --location 'http://localhost:8085/api/v1/dashboard/trends' \
--header 'Authorization: Bearer <TOKEN>'
```

### 5.3 Category Summary (Analyst, Admin)
```bash
curl --location 'http://localhost:8085/api/v1/dashboard/category?type=expense' \
--header 'Authorization: Bearer <TOKEN>'
```

### 5.4 Recent Activity (All roles)
```bash
curl --location 'http://localhost:8085/api/v1/dashboard/recent' \
--header 'Authorization: Bearer <TOKEN>'
```

---

## 6. Error Responses

```json
{
  "error_code": "FD_XX_NN",
  "error": "Human-readable error message"
}
```

| Code | HTTP | Description |
|---|---|---|
| `FD_AU_03` | 401 | Missing Authorization header |
| `FD_AU_04` | 401 | Invalid Authorization header format |
| `FD_AU_02` | 401 | Invalid or expired token |
| `FD_FB_02` | 403 | Insufficient role for this action |
| `FD_FB_01` | 403 | Permission denied (not admin, not self) |
| `FD_FB_03` | 403 | User account is inactive |
| `FD_VE_01` | 400 | Field validation failed |
| `FD_VE_02` | 400 | Invalid request body |
| `FD_VE_05` | 400 | Invalid email or password |
| `FD_VE_06` | 400 | Email already exists |
| `FD_NA_02` | 404 | User not found |
| `FD_NA_03` | 404 | Record not found |
| `FD_RL_01` | 429 | Rate limit exceeded |
| `FD_IE_01` | 500 | Unexpected internal error |

---

## 7. Step-by-Step Testing Flow

### Step 1: Admin user (auto-seeded)
Admin is auto-created on first startup from `.env`:
```
ADMIN_EMAIL=admin@finance.com
ADMIN_PASSWORD=Admin@123!
```

### Step 2: Login as admin
```bash
curl --location 'http://localhost:8085/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data '{
    "email": "admin@finance.com",
    "password": "Admin@123!"
}'
```
Copy `access_token` from the response — use it as `<TOKEN>` below.

### Step 3: Create analyst and viewer users
```bash
curl --location 'http://localhost:8085/api/v1/users' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "email": "analyst@test.com",
    "password": "Analyst@123!",
    "first_name": "Ana",
    "last_name": "Lyst",
    "role": "analyst"
}'
```

```bash
curl --location 'http://localhost:8085/api/v1/users' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "email": "viewer@test.com",
    "password": "Viewer@123!",
    "first_name": "View",
    "last_name": "Er",
    "role": "viewer"
}'
```

### Step 4: Create financial records
```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "amount": 75000,
    "type": "income",
    "category": "salary",
    "date": "2025-01-15",
    "description": "January salary"
}'
```

```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "amount": 1200,
    "type": "expense",
    "category": "food",
    "date": "2025-01-16",
    "description": "Groceries and dining"
}'
```

```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "amount": 5000,
    "type": "expense",
    "category": "transport",
    "date": "2025-01-17",
    "description": "Monthly fuel",
    "tags": ["fuel", "recurring"]
}'
```

### Step 5: Test RBAC — viewer tries to create record (should fail)
Login as viewer first:
```bash
curl --location 'http://localhost:8085/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data '{
    "email": "viewer@test.com",
    "password": "Viewer@123!"
}'
```

Then try creating a record with the viewer token (expect 403):
```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <VIEWER_TOKEN>' \
--data '{
    "amount": 100,
    "type": "expense",
    "category": "food",
    "date": "2025-01-18",
    "description": "test"
}'
```

### Step 6: Test dashboard (login as analyst first)
```bash
curl --location 'http://localhost:8085/api/v1/auth/login' \
--header 'Content-Type: application/json' \
--data '{
    "email": "analyst@test.com",
    "password": "Analyst@123!"
}'
```

```bash
curl --location 'http://localhost:8085/api/v1/dashboard/summary' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/dashboard/trends' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/dashboard/category?type=expense' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/dashboard/recent' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

### Step 7: Test record filtering and search
```bash
curl --location 'http://localhost:8085/api/v1/records?type=expense' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/records?date_from=2025-01-15&date_to=2025-01-17' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/records?search=groceries' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/records?sort_by=amount&sort_dir=desc' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

```bash
curl --location 'http://localhost:8085/api/v1/records?page=1&per_page=2' \
--header 'Authorization: Bearer <ANALYST_TOKEN>'
```

### Step 8: Test soft delete (admin token)
```bash
curl --location --request DELETE 'http://localhost:8085/api/v1/records/<record_id>' \
--header 'Authorization: Bearer <TOKEN>'
```

Verify it's gone:
```bash
curl --location 'http://localhost:8085/api/v1/records' \
--header 'Authorization: Bearer <TOKEN>'
```

### Step 9: Test token refresh and logout
```bash
curl --location 'http://localhost:8085/api/v1/auth/refresh' \
--header 'Content-Type: application/json' \
--data '{
    "refresh_token": "<REFRESH_TOKEN>"
}'
```

```bash
curl --location 'http://localhost:8085/api/v1/auth/logout' \
--header 'Content-Type: application/json' \
--data '{
    "refresh_token": "<REFRESH_TOKEN>"
}'
```

Try refreshing again with the same token (expect 401):
```bash
curl --location 'http://localhost:8085/api/v1/auth/refresh' \
--header 'Content-Type: application/json' \
--data '{
    "refresh_token": "<REFRESH_TOKEN>"
}'
```

### Step 10: Test change password
```bash
curl --location 'http://localhost:8085/api/v1/auth/change-password' \
--header 'Content-Type: application/json' \
--header 'Authorization: Bearer <TOKEN>' \
--data '{
    "old_password": "Admin@123!",
    "new_password": "NewAdmin@456!"
}'
```
