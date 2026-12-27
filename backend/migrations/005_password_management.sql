-- T-04.09 reset request and fixed-window state; operational tables remain read-only.
SET XACT_ABORT ON;
BEGIN TRANSACTION;

CREATE TABLE dbo.tbl_account_password_reset (
    ResetRequestID uniqueidentifier NOT NULL,
    NIK nvarchar(10) NULL,
    EmailHash binary(32) NOT NULL,
    WindowStartedAt datetime2(7) NOT NULL,
    TokenHash binary(32) NULL,
    CreatedAt datetime2(7) NOT NULL,
    ExpiresAt datetime2(7) NULL,
    UsedAt datetime2(7) NULL,
    RevokedAt datetime2(7) NULL,
    Status varchar(16) NOT NULL,
    DeliveryStatus varchar(16) NOT NULL,
    CONSTRAINT PK_tbl_account_password_reset PRIMARY KEY (ResetRequestID),
    CONSTRAINT FK_tbl_account_password_reset_account FOREIGN KEY (NIK) REFERENCES dbo.tbl_account (NIK),
    CONSTRAINT CK_tbl_account_password_reset_Status CHECK (Status IN ('Issued','Superseded','Completed')),
    CONSTRAINT CK_tbl_account_password_reset_Delivery CHECK (DeliveryStatus IN ('Pending','Accepted','Failed','NotApplicable')),
    CONSTRAINT CK_tbl_account_password_reset_TokenState CHECK (
        (NIK IS NULL AND TokenHash IS NULL AND ExpiresAt IS NULL AND DeliveryStatus='NotApplicable') OR
        (NIK IS NOT NULL AND TokenHash IS NOT NULL AND ExpiresAt IS NOT NULL AND ExpiresAt>CreatedAt AND DeliveryStatus<>'NotApplicable')
    )
);

CREATE UNIQUE INDEX UX_tbl_account_password_reset_TokenHash
    ON dbo.tbl_account_password_reset (TokenHash) WHERE TokenHash IS NOT NULL;
CREATE INDEX IX_tbl_account_password_reset_EmailWindow
    ON dbo.tbl_account_password_reset (EmailHash, WindowStartedAt DESC, CreatedAt);
CREATE INDEX IX_tbl_account_password_reset_AccountStatus
    ON dbo.tbl_account_password_reset (NIK, Status, CreatedAt DESC) WHERE NIK IS NOT NULL;

COMMIT TRANSACTION;
