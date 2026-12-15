CREATE TABLE dbo.notes (
    id bigint IDENTITY(1,1) PRIMARY KEY,
    body nvarchar(1000) NOT NULL,
    created_at datetime2(7) NOT NULL CONSTRAINT DF_notes_created DEFAULT SYSUTCDATETIME()
);
