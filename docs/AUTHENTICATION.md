# Accounts and role-based access

LCE Studio requires a local account for application APIs. Accounts share one
studio's designs, catalogs and recorded evidence. Roles control actions in that
shared workspace; this is not a tenant or per-project ownership system.

| Role | Read and inspect | Author, install and execute | Manage accounts | Backup, reset and restore |
| --- | --- | --- | --- | --- |
| Viewer | Yes | No | No | No |
| Engineer | Yes | Yes | No | No |
| Admin | Yes | Yes | Yes | Yes |

Read-only inspection includes explicitly allowed compilation, definition/port
resolution, lock preparation and validation APIs that do not persist a change or
run. Other POST/PUT/PATCH/DELETE operations require an Engineer or Admin. Every
authenticated unsafe request, including inspection, requires a valid CSRF token.
Account administration and all backup contents/actions require Admin, including
GET requests. The health endpoint and sign-in/setup session discovery are public.

## First administrator

Start the app using the README instructions. Existing application data is kept;
the upgrade adds account, session and sign-in-throttle tables.

1. Open the studio. With no accounts, it shows **Set up the administrator**.
2. Obtain the setup token from the server startup log. With Compose, use
   `docker compose logs studio`. This token is available only to the operator;
   it is never returned by a public API.
3. Enter that token, a username, display name and a password of 15–128 Unicode
   characters. Spaces are meaningful. Create the account.
4. Use **Manage accounts** in the account toolbar to create additional users and
   assign roles. There is no public registration and no default password.

Only one bootstrap succeeds, including simultaneous requests from separate
servers. After an account exists, the setup token cannot create another account.
Without a configured token, restarting an uninitialized server generates a new
one. Operators can supply `STUDIO_SETUP_TOKEN` (at least 32 characters) or, for a
native server, `STUDIO_SETUP_TOKEN_FILE`. Keep the value outside source control.

## Sessions and account administration

The browser receives an opaque session in an HttpOnly, SameSite=Strict cookie.
Passwords and raw session tokens are never stored in application backups. Password
hashing uses the standard library's salted PBKDF2-HMAC-SHA256 with 600,000
iterations. PostgreSQL stores hashes of session and CSRF tokens. Session lifetime
is 12 hours with a 30-minute idle timeout; each account has at most 20 sessions.

Every application request resolves the current active account and role. Signing
out revokes that session on the server. Changing a password, disabling an account
or changing its role revokes all its sessions. Sign-in replaces an earlier browser
session atomically. At least one active administrator must remain; concurrent
account changes cannot remove the last one.

Failed sign-ins have generic responses and persistent throttles: five failures
per account or twenty per source within fifteen minutes. Source identity uses the
direct peer address, not an untrusted forwarded-address header. A reverse proxy
may add its own perimeter throttling. Passwords and session tokens are not logged.

Use HTTPS for remote access. Set `STUDIO_SECURE_COOKIES=true` when HTTPS terminates
at a reverse proxy; cookies are also Secure when the Go server receives TLS
directly. The default Compose port remains bound to localhost for local HTTP use.
The proxy must preserve the public Host and Origin and serve the API and frontend
from the same origin. Forwarded headers alone do not enable Secure cookies.

## Browser drafts and recovery

Signing in mounts a fresh application state for that user. IndexedDB draft keys
are namespaced by account ID; requests and asynchronous writes from a previous
account cannot populate another account's workspace. On upgrade, the first
administrator to open this browser claims its older unscoped drafts once. The
original entries are retained for recovery. Later accounts start independently.

Signing in or out notifies other tabs using nonce-only browser messages. They
close their stale workspace and offer session discovery again. Opening another
tab normally does not sign out existing tabs. Protected responses carry the
authenticated account identity, and older request generations are discarded.

Voluntary sign-out waits for drafts to save. Resolve or export any conflicting
or failed drafts before signing out. An API request that detects an expired or
revoked session closes the authenticated workspace; saved drafts remain available
at the next sign-in.

Backup/reset/restore changes the shared application data but preserves current
accounts, password hashes, sessions and sign-in throttles. Account tables are
outside the application archive allowlist. Browser archives contain only the
current administrator's drafts; restoring them remaps those drafts to the current
administrator and preserves other accounts' local drafts. Credentials require a
separate operator-managed PostgreSQL backup.

## Operator recovery

The administrator CLI requires direct access to `DATABASE_URL`, which is already
an operator-level capability. It does not provide an unauthenticated HTTP reset.
Pass a password through a file, nonterminal stdin, or `STUDIO_ADMIN_PASSWORD`,
never a command-line argument. For example:

```sh
go run ./cmd/studio-admin bootstrap -username admin -password-file /secure/admin-password
go run ./cmd/studio-admin list
go run ./cmd/studio-admin create -username engineer -role engineer -password-file /secure/engineer-password
go run ./cmd/studio-admin recover -username admin -password-file /secure/replacement-password
```

Recovery restores an existing account to active Admin and revokes its sessions.
It does not overwrite application data or print passwords.

## HTTP and automated clients

All routes use `/api/auth`. Setup/login return a session description with the
current user, role permissions and CSRF token; the session secret stays in the
cookie. GET `/session` discovers or resumes the current session. POST `/logout`
ends it. POST `/password` takes `currentPassword` and `newPassword`. Admins use
GET/POST `/users` and PATCH `/users/{id}` to manage accounts.

Keep the returned cookie and send `X-CSRF-Token` on unsafe requests. Application
requests also retain the existing `X-Studio-Epoch` maintenance protection.
Unauthorized requests return 401, forbidden actions/CSRF failures 403, immutable
account conflicts/last-admin protection 409 and throttled sign-ins 429.

Acceptance scripts use `scripts/auth-client.mjs`. Supply `STUDIO_TEST_USERNAME`
and `STUDIO_TEST_PASSWORD` for an authorized account. On a disposable uninitialized
test instance, also supply its configured `STUDIO_SETUP_TOKEN`. The browser
authentication suite exercises first-account setup, account administration,
Engineer writes, Viewer restrictions, password/session revocation and draft
isolation. Test credentials in CI apply only to its disposable PostgreSQL service.

Design references: [OWASP password storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html),
[session management](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
and [authorization](https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Cheat_Sheet.html).
