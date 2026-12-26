-- T-04.06.09 / BE-10-02 Service Hours physical table migration.
-- Schema source: docs/database/service-hours-configuration.md.
-- This migration creates structure only; it does not seed schedule rows,
-- grant permissions, or modify operational tables.
-- Applied to the approved Development database on 26 December 2026.

SET XACT_ABORT ON;
BEGIN TRANSACTION;

CREATE TABLE dbo.tbl_service_hours (
    hari tinyint NOT NULL,
    jam_buka time(0) NOT NULL,
    jam_tutup time(0) NOT NULL,
    CONSTRAINT PK_tbl_service_hours PRIMARY KEY (hari),
    CONSTRAINT CK_tbl_service_hours_hari CHECK (hari BETWEEN 1 AND 7),
    CONSTRAINT CK_tbl_service_hours_interval CHECK (jam_buka < jam_tutup)
);

COMMIT TRANSACTION;
