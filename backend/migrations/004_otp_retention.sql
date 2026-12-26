-- T-04.07: preserve verification evidence and terminal timestamps.
-- Applied to the approved Development database on 26 December 2026.
-- Other environments require separate review and approval.
-- Existing terminal timestamps without reliable source data are conservatively
-- set to migration time; this may delay deletion but will not delete early.

SET XACT_ABORT ON;
BEGIN TRANSACTION;

ALTER TABLE dbo.tbl_account_activation ADD VerifiedEmail nvarchar(254) NULL, EmailVerifiedAt datetime2(7) NULL;
ALTER TABLE dbo.tbl_account_otp ADD TerminalAt datetime2(7) NULL;

EXEC sys.sp_executesql N'UPDATE dbo.tbl_account_otp
SET TerminalAt = CASE
    WHEN Status = ''Verified'' AND VerifiedAt IS NOT NULL THEN VerifiedAt
    WHEN Status = ''Invalidated'' AND InvalidatedAt IS NOT NULL THEN InvalidatedAt
    ELSE SYSUTCDATETIME()
END
WHERE Status IN (''Verified'',''Expired'',''Invalidated'',''Locked'');';

EXEC sys.sp_executesql N'UPDATE a
SET VerifiedEmail = o.EmailAtIssue, EmailVerifiedAt = o.VerifiedAt
FROM dbo.tbl_account_activation a
CROSS APPLY (
    SELECT TOP (1) Status, EmailAtIssue, VerifiedAt
    FROM dbo.tbl_account_otp
    WHERE ActivationID = a.ActivationID
    ORDER BY CreatedAt DESC, OTPID DESC
) o
WHERE a.Status = ''InProgress'' AND o.Status = ''Verified''
  AND o.EmailAtIssue IS NOT NULL AND o.VerifiedAt IS NOT NULL;';

EXEC sys.sp_executesql N'ALTER TABLE dbo.tbl_account_activation ADD CONSTRAINT CK_tbl_account_activation_VerifiedEmail
    CHECK ((VerifiedEmail IS NULL AND EmailVerifiedAt IS NULL) OR (VerifiedEmail IS NOT NULL AND EmailVerifiedAt IS NOT NULL));';
EXEC sys.sp_executesql N'ALTER TABLE dbo.tbl_account_otp ADD CONSTRAINT CK_tbl_account_otp_TerminalAt
    CHECK ((Status = ''Active'' AND TerminalAt IS NULL) OR (Status IN (''Verified'',''Expired'',''Invalidated'',''Locked'') AND TerminalAt IS NOT NULL));';

EXEC sys.sp_executesql N'CREATE INDEX IX_tbl_account_otp_TerminalAt ON dbo.tbl_account_otp (TerminalAt) WHERE TerminalAt IS NOT NULL;';

COMMIT TRANSACTION;
