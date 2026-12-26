# T-04.07 Authentication Schema and Password Pepper

**Status:** Project Owner authorized preparation and implementation for T-04.07 and application of both migrations to Development on 26 December 2026.

## Scope

This decision defines the internal SQL Server schema required by the authentication module and the password pepper processing model. The operational tables remain read-only.

## Schema recommendation

The migration creates the five designed internal tables \`dbo.tbl_account\`, \`dbo.tbl_account_activation\`, \`dbo.tbl_account_otp\`, \`dbo.tbl_account_device\`, and \`dbo.tbl_account_session\`, plus \`dbo.tbl_account_refresh_token\` and \`dbo.tbl_auth_audit_log\`.

- \`tbl_account.NIK\` is \`nvarchar(10)\` and references \`dbo.dbAnggota.NIK\`. The account email is \`nvarchar(254)\` and is not unique. Account password hashes use the designed \`varchar(512)\` PHC representation.
- \`PasswordPepperVersion\` records which backend-managed pepper key verifies the account hash. It is null only when \`PasswordHash\` is null.
- Activation rows retain the approved logical states \`Ready\`, \`InProgress\`, and \`Activated\`; \`NotPrepared\` is a pre-account state and does not require an activation row. A filtered unique index allows at most one open activation per NIK.
- An activation credential is a cryptographically random opaque value, returned only when Start Activation issues or rotates it. SQL Server stores only its SHA-256 digest and an absolute UTC expiry five minutes after issuance. Reissuing Start Activation for the same open activation rotates the credential and invalidates its predecessor.
- OTP rows store HMAC-SHA-256 digests, never plaintext codes. A key version is stored for verification after key rotation. Only one OTP can be active per activation. Existing OTP rows remain available for history; retention is not implemented by this schema decision.
- Device identity is unique within an account, not globally. Session rows reference both the account and its device. An account/device pair has at most one unrevoked session; expired rows must be marked expired/revoked transactionally before a replacement session is inserted.
- Refresh token hashes are kept in a separate history table. Rotation marks the previous record used and inserts a new token hash in the same transaction. Reuse of a used token can therefore identify and revoke the associated session. Token plaintext is never stored.
- The audit table contains event metadata only. Passwords, hashes, OTPs, tokens, pepper material, database credentials, and request bodies are excluded. Application access should be insert-only; this migration does not grant permissions.
- The five internal tables use foreign keys without cascading deletes. The application must lock the account row while enforcing the five-active-device limit and creating a session.

All timestamps use \`datetime2(7)\` in UTC. Activation and session invariants requiring current-time checks are enforced in transactional backend code rather than time-dependent SQL filtered indexes.

## Password pepper recommendation

The backend computes \`HMAC-SHA-256(pepperKey, domainSeparator || passwordBytes)\` and passes the 32-byte result to Argon2id. The domain separator is a fixed, versioned application context, not secret material. Argon2id continues to use the T-02.19 baseline: memory 19 MiB, time cost 2, parallelism 1, random 16-byte salt, and 32-byte output, encoded as a PHC string.

The pepper keyring is supplied only through protected environment/secret configuration, with a configured active version and a map of accepted versions to key bytes. Key version is stored alongside each password hash. New hashes use the active key. Verification uses the recorded version. After a successful password verification with a non-active key or weaker Argon2id parameters, the backend rehashes with the active key and baseline parameters. Missing key versions fail closed. Development and Production keys are distinct; no key value is placed in source, SQL, logs, or Flutter.

This application-level prehash design is selected because Go's \`golang.org/x/crypto/argon2\` API does not expose Argon2's optional secret input. HMAC keeps the pepper out of SQL and avoids treating a concatenated secret as password text. OWASP recommends keeping peppers outside the password database; the RFC 9106 parameter guidance is not copied over the already approved T-02.19 baseline. Benchmark evidence is still required before Production use, and no Production secret is created by this task.

## Activation and token API payloads

### Owner decision — shared temporary activation password

On 26 December 2026 the Project Owner explicitly replaced the per-member
temporary-password decision in Handover v70 §§41.2 and 56.2: unactivated
accounts prepared by Pengurus use the shared secret supplied through
`AUTH_ACTIVATION_TEMPORARY_PASSWORD` in the environment. The secret is not
recorded in the repository. After activation, personal passwords continue to
use the individually salted and peppered Argon2id hash. Handover v71.0
sections 41.2, 56.2 and 159, PRD v3.1, FRD Induk v2.5 and Manifest v53.0
record this newer decision; previous versions remain as prior snapshots.

To prevent takeover after OTP verification, issuing a replacement activation
credential invalidates active OTPs and clears any verified-email proof in the
same transaction. The existing resend cooldown and quota remain in effect; a
new OTP must be sent and verified. This supersedes the earlier statement below
that open-process progress is retained without qualification.

The existing paths and security schemes remain unchanged. Start Activation returns \`activationId\`, \`activationCredential\`, and \`activationCredentialExpiresAt\`. The credential is sent only in the \`Authorization: Activation\` header to activation endpoints; it is never placed in a path or query parameter. Restarting Start Activation for an open process returns the same activation ID with a newly rotated credential and invalidates existing OTP verification as described in the newer decision above.

Login and successful refresh return \`tokenType\`, \`accessToken\`, \`accessTokenExpiresAt\`, \`refreshToken\`, and \`refreshTokenExpiresAt\` in the existing success envelope. Logout returns \`data: null\`; current-session validation returns a minimal valid/expiry payload. Token values are opaque, are never logged, and use the existing OpenAPI BearerAuth transport for access tokens. Refresh token rotation and reuse detection follow Handover v70.0 §57.

## Resend configuration

The application uses Resend's HTTPS email API at the fixed provider endpoint. Development and Production supply separate \`RESEND_API_KEY\` and \`RESEND_FROM_EMAIL\` values through protected environment/secret configuration. \`RESEND_FROM_NAME\` is optional. \`RESEND_REQUEST_TIMEOUT\` is required and has no code default. The API key must be a sending-scoped key restricted to the verified sender domain where available. No actual key or production sender identity is committed.

## Constraints and follow-up

- This decision selects Resend; environment-specific credentials and sender addresses are supplied outside the repository.
- Submit Activation Email requires both the registered email and the shared temporary password. The backend validates the prepared account and email before OTP delivery.
- Start Activation requires the shared temporary password. The backend verifies it under the account lock before issuing or rotating the activation credential; rotation clears previous OTP evidence as described above. Submit Activation Email retains its temporary-password check.
- Login requires app-managed device metadata: a random installation identifier, device name, device type, operating system, and optional app version. The identifier is not an IMEI or NIK. Database-backed field sizes follow the approved internal schema.
- For activation passwords, the Project Owner approved ASCII letters and digits only (`A–Z`, `a–z`, `0–9`), minimum eight characters, with matching confirmation and no product maximum. This decision applies to activation; other password flows require their own applicable decisions.
- The Owner selected the existing `Koperasi` Development database for integration. Operational tables remain read-only; tests must use synthetic, mock, stub, or isolated test data as required by `AGENTS.md`.
- The Owner explicitly accepted that the current Development SQL login is `sysadmin`/`db_owner` and that SQL Server cannot enforce audit insert-only permissions for that login. Application code remains append-only for audit and keeps the five operational tables read-only. This exception is Development-only; Production requires a non-administrative application login and enforced audit permissions. No database permissions were changed.
- The Owner approved `EmailAtIssue` on the OTP record to bind verification to the registered email at sending time. Migration 003 was applied to Development `Koperasi` on `VIVOBOOK-X515EA`; pre-existing NULL values do not establish a verified email. OTP verification and activation completion require an exact match with the current account email.
- The Owner approved authentication error mappings: invalid input 422 `VALIDATION_ERROR`, invalid credentials 401 `INVALID_CREDENTIALS`, invalid session or activation credential 401 `SESSION_INVALID`, inactive member 403 `MEMBER_INACTIVE`, sixth active device 409 `DEVICE_LIMIT_EXCEEDED`, limit exceeded 429 `RATE_LIMIT_EXCEEDED`, closed service 403 `SERVICE_CLOSED`, and unavailable database/service 503 `SERVICE_UNAVAILABLE`. Existing approved specific business messages remain applicable.
- The Owner approved active-device response fields `deviceId`, `deviceName`, `deviceType`, `operatingSystem`, nullable `appVersion`, `lastActiveAt`, and `isCurrent`; device status contains `deviceId` and `active`.
- After the migrations, the Owner provided an existing synthetic member and configured the seven Development service-hours rows. A single synthetic internal account was prepared with a uniquely salted temporary-password hash and an audit entry; no operational-table row was changed. Development keyrings and approved HTTP timeouts were configured locally in the ignored `.env` file without recording their values here.
- The Development authentication listener was exercised on loopback: Start Activation returned HTTP 200, Submit Activation Email returned HTTP 200 through Resend, and Get Activation Status returned `InProgress`. A wrong temporary password returned HTTP 401 without replacing the valid activation credential. The Owner subsequently reported that the Postman flow from beginning to end produced the expected results; individual outputs and negative-case evidence were not provided. Provider acceptance alone is not proof of inbox delivery.
- The Owner approved a provisional Development single-instance global token bucket with refill of five requests per second and capacity of 20 requests. This is a global additional layer; endpoint limits remain in force. Reject requests above the limit with HTTP 429 and fail closed for sensitive endpoints if the limiter is unavailable. Production limits and shared storage for multi-instance deployment remain unresolved. Measure sustained throughput with representative synthetic requests and SQL Server, then review the limit; an initial proposal is 50% of measured sustained throughput meeting agreed latency/error objectives. The local Argon2id microbenchmark measured approximately 21.2 ms per hash and 19.9 MB allocated per operation (105 iterations, 26 December 2026), not endpoint throughput.
- Roadmap REV30 already records parent T-04.06 as Completed by Project Owner direction; its nine subtasks remain Not Started. No Roadmap change is needed for that correction.
- Authentication audit retention and a distributed rate-limit store remain undecided. Handover §53.7 independently confirms OTP retention for 90 days after terminal status; the scheduled cleanup and required terminal timestamps still need implementation review. The approved provisional Development global limit is recorded above.
- On 26 December 2026 the Owner approved application of migrations 001 and 002. Both were applied to the Development database `Koperasi` on `VIVOBOOK-X515EA`; metadata checks confirmed the eight tables and their indexes, foreign keys, and check constraints. No rows were seeded and no permissions were granted. This does not establish application runtime readiness or approve application to any other environment.

## Sources

- Handover Summary v70.0, §§41.2–41.6 and 53–61.
- KFCIS \`AGENTS.md\`, database and security rules.
- OpenAPI \`openapi.yaml\` for endpoint contract; the approved activation and login request fields are documented there.
- OWASP Password Storage Cheat Sheet: https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html
- RFC 9106: https://www.rfc-editor.org/rfc/rfc9106.html
- Resend email API and sending-key permissions: https://resend.com/features/email-api and https://resend.com/docs/dashboard/api-keys/permissions
