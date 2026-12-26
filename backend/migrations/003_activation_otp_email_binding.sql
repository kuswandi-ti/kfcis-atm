-- T-04.07: bind an OTP issuance to the email it verified.
-- Existing OTP rows intentionally remain NULL and cannot prove an email match.
-- Applied to the approved Development database on 26 December 2026.

SET XACT_ABORT ON;
BEGIN TRANSACTION;

ALTER TABLE dbo.tbl_account_otp ADD EmailAtIssue nvarchar(254) NULL;

COMMIT TRANSACTION;
