-- T-04.07 internal authentication schema.
-- Applied to the approved Development database on 26 December 2026.
-- The five operational tables are referenced read-only and are not modified.

SET XACT_ABORT ON;
BEGIN TRANSACTION;

CREATE TABLE dbo.tbl_account (
    NIK nvarchar(10) NOT NULL,
    Email nvarchar(254) NOT NULL,
    PasswordHash varchar(512) NULL,
    PasswordPepperVersion smallint NULL,
    EmailVerifiedAt datetime2(7) NULL,
    ActivationDate datetime2(7) NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_CreatedAt DEFAULT SYSUTCDATETIME(),
    UpdatedAt datetime2(7) NULL,
    FailedLoginAttempts int NOT NULL CONSTRAINT DF_tbl_account_FailedLoginAttempts DEFAULT (0),
    LockedUntil datetime2(7) NULL,
    CONSTRAINT PK_tbl_account PRIMARY KEY (NIK),
    CONSTRAINT FK_tbl_account_dbAnggota FOREIGN KEY (NIK) REFERENCES dbo.dbAnggota (NIK),
    CONSTRAINT CK_tbl_account_PepperVersion CHECK (
        (PasswordHash IS NULL AND PasswordPepperVersion IS NULL) OR
        (PasswordHash IS NOT NULL AND PasswordPepperVersion IS NOT NULL AND PasswordPepperVersion > 0)
    ),
    CONSTRAINT CK_tbl_account_FailedLoginAttempts CHECK (FailedLoginAttempts >= 0)
);

CREATE INDEX IX_tbl_account_Email ON dbo.tbl_account (Email);

CREATE TABLE dbo.tbl_account_activation (
    ActivationID uniqueidentifier NOT NULL,
    NIK nvarchar(10) NOT NULL,
    Status varchar(16) NOT NULL,
    ActivationCredentialHash binary(32) NOT NULL,
    CredentialExpiresAt datetime2(7) NOT NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_activation_CreatedAt DEFAULT SYSUTCDATETIME(),
    LastSentAt datetime2(7) NULL,
    ResendCount smallint NOT NULL CONSTRAINT DF_tbl_account_activation_ResendCount DEFAULT (0),
    ResendLockedUntil datetime2(7) NULL,
    CompletedAt datetime2(7) NULL,
    CONSTRAINT PK_tbl_account_activation PRIMARY KEY (ActivationID),
    CONSTRAINT FK_tbl_account_activation_account FOREIGN KEY (NIK) REFERENCES dbo.tbl_account (NIK),
    CONSTRAINT CK_tbl_account_activation_Status CHECK (Status IN ('Ready', 'InProgress', 'Activated')),
    CONSTRAINT CK_tbl_account_activation_ResendCount CHECK (ResendCount BETWEEN 0 AND 5),
    CONSTRAINT CK_tbl_account_activation_CredentialExpiry CHECK (CredentialExpiresAt > CreatedAt)
);

CREATE UNIQUE INDEX UX_tbl_account_activation_CredentialHash
    ON dbo.tbl_account_activation (ActivationCredentialHash);
CREATE UNIQUE INDEX UX_tbl_account_activation_OpenNIK
    ON dbo.tbl_account_activation (NIK)
    WHERE Status IN ('Ready', 'InProgress');

CREATE TABLE dbo.tbl_account_otp (
    OTPID uniqueidentifier NOT NULL,
    ActivationID uniqueidentifier NOT NULL,
    OTPHash binary(32) NOT NULL,
    OTPKeyVersion smallint NOT NULL,
    Status varchar(12) NOT NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_otp_CreatedAt DEFAULT SYSUTCDATETIME(),
    OTPExpiresAt datetime2(7) NOT NULL,
    FailedAttempts smallint NOT NULL CONSTRAINT DF_tbl_account_otp_FailedAttempts DEFAULT (0),
    VerifiedAt datetime2(7) NULL,
    InvalidatedAt datetime2(7) NULL,
    CONSTRAINT PK_tbl_account_otp PRIMARY KEY (OTPID),
    CONSTRAINT FK_tbl_account_otp_activation FOREIGN KEY (ActivationID) REFERENCES dbo.tbl_account_activation (ActivationID),
    CONSTRAINT CK_tbl_account_otp_Status CHECK (Status IN ('Active', 'Verified', 'Expired', 'Invalidated', 'Locked')),
    CONSTRAINT CK_tbl_account_otp_KeyVersion CHECK (OTPKeyVersion > 0),
    CONSTRAINT CK_tbl_account_otp_FailedAttempts CHECK (FailedAttempts BETWEEN 0 AND 3),
    CONSTRAINT CK_tbl_account_otp_Expiry CHECK (OTPExpiresAt > CreatedAt)
);

CREATE UNIQUE INDEX UX_tbl_account_otp_ActiveActivation
    ON dbo.tbl_account_otp (ActivationID)
    WHERE Status = 'Active';

CREATE TABLE dbo.tbl_account_device (
    DeviceID uniqueidentifier NOT NULL,
    NIK nvarchar(10) NOT NULL,
    DeviceIdentifier nvarchar(256) NOT NULL,
    DeviceName nvarchar(100) NOT NULL,
    DeviceType nvarchar(50) NOT NULL,
    OperatingSystem nvarchar(100) NOT NULL,
    AppVersion nvarchar(32) NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_device_CreatedAt DEFAULT SYSUTCDATETIME(),
    LastLoginAt datetime2(7) NULL,
    LastActiveAt datetime2(7) NULL,
    RevokedAt datetime2(7) NULL,
    CONSTRAINT PK_tbl_account_device PRIMARY KEY (DeviceID),
    CONSTRAINT UQ_tbl_account_device_DeviceNIK UNIQUE (DeviceID, NIK),
    CONSTRAINT UQ_tbl_account_device_AccountIdentifier UNIQUE (NIK, DeviceIdentifier),
    CONSTRAINT FK_tbl_account_device_account FOREIGN KEY (NIK) REFERENCES dbo.tbl_account (NIK)
);

CREATE TABLE dbo.tbl_account_session (
    SessionID uniqueidentifier NOT NULL,
    NIK nvarchar(10) NOT NULL,
    DeviceID uniqueidentifier NOT NULL,
    AccessTokenHash binary(32) NOT NULL,
    AccessTokenExpiresAt datetime2(7) NOT NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_session_CreatedAt DEFAULT SYSUTCDATETIME(),
    LastActiveAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_session_LastActiveAt DEFAULT SYSUTCDATETIME(),
    RefreshExpiresAt datetime2(7) NOT NULL,
    RevokedAt datetime2(7) NULL,
    RevokeReason varchar(32) NULL,
    CONSTRAINT PK_tbl_account_session PRIMARY KEY (SessionID),
    CONSTRAINT UQ_tbl_account_session_SessionNIK UNIQUE (SessionID, NIK),
    CONSTRAINT FK_tbl_account_session_account FOREIGN KEY (NIK) REFERENCES dbo.tbl_account (NIK),
    CONSTRAINT FK_tbl_account_session_device FOREIGN KEY (DeviceID, NIK) REFERENCES dbo.tbl_account_device (DeviceID, NIK),
    CONSTRAINT CK_tbl_account_session_Expiry CHECK (RefreshExpiresAt >= AccessTokenExpiresAt),
    CONSTRAINT CK_tbl_account_session_RevokeReason CHECK (
        (RevokedAt IS NULL AND RevokeReason IS NULL) OR
        (RevokedAt IS NOT NULL AND RevokeReason IS NOT NULL)
    )
);

CREATE UNIQUE INDEX UX_tbl_account_session_AccessTokenHash ON dbo.tbl_account_session (AccessTokenHash);
CREATE UNIQUE INDEX UX_tbl_account_session_ActiveDevice
    ON dbo.tbl_account_session (NIK, DeviceID)
    WHERE RevokedAt IS NULL;

CREATE TABLE dbo.tbl_account_refresh_token (
    RefreshTokenID uniqueidentifier NOT NULL,
    SessionID uniqueidentifier NOT NULL,
    NIK nvarchar(10) NOT NULL,
    TokenHash binary(32) NOT NULL,
    CreatedAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_account_refresh_token_CreatedAt DEFAULT SYSUTCDATETIME(),
    ExpiresAt datetime2(7) NOT NULL,
    UsedAt datetime2(7) NULL,
    RevokedAt datetime2(7) NULL,
    CONSTRAINT PK_tbl_account_refresh_token PRIMARY KEY (RefreshTokenID),
    CONSTRAINT FK_tbl_account_refresh_token_session FOREIGN KEY (SessionID, NIK) REFERENCES dbo.tbl_account_session (SessionID, NIK),
    CONSTRAINT UQ_tbl_account_refresh_token_TokenHash UNIQUE (TokenHash),
    CONSTRAINT CK_tbl_account_refresh_token_Expiry CHECK (ExpiresAt > CreatedAt)
);

CREATE UNIQUE INDEX UX_tbl_account_refresh_token_CurrentSession
    ON dbo.tbl_account_refresh_token (SessionID)
    WHERE UsedAt IS NULL AND RevokedAt IS NULL;

CREATE TABLE dbo.tbl_auth_audit_log (
    AuditEventID bigint IDENTITY(1,1) NOT NULL,
    OccurredAt datetime2(7) NOT NULL CONSTRAINT DF_tbl_auth_audit_log_OccurredAt DEFAULT SYSUTCDATETIME(),
    EventType varchar(40) NOT NULL,
    NIK nvarchar(10) NULL,
    DeviceID uniqueidentifier NULL,
    SessionID uniqueidentifier NULL,
    ClientIP varchar(45) NULL,
    Outcome varchar(8) NOT NULL,
    FailureCategory varchar(40) NULL,
    RequestID varchar(128) NULL,
    CONSTRAINT PK_tbl_auth_audit_log PRIMARY KEY (AuditEventID),
    CONSTRAINT CK_tbl_auth_audit_log_Outcome CHECK (Outcome IN ('Success', 'Failed'))
);

CREATE INDEX IX_tbl_auth_audit_log_NIK_OccurredAt ON dbo.tbl_auth_audit_log (NIK, OccurredAt DESC);

COMMIT TRANSACTION;
