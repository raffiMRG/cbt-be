DROP PROCEDURE IF EXISTS ensure_proctoring_schema;

DELIMITER //
CREATE PROCEDURE ensure_proctoring_schema()
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = DATABASE()
      AND table_name = 'exams'
      AND column_name = 'violation_limit'
  ) THEN
    ALTER TABLE exams
      ADD COLUMN violation_limit INT NOT NULL DEFAULT 3 AFTER max_attempts;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = DATABASE()
      AND table_name = 'proctoring_snapshots'
      AND column_name = 'original_name'
  ) THEN
    ALTER TABLE proctoring_snapshots
      ADD COLUMN original_name VARCHAR(255) NOT NULL DEFAULT '' AFTER file_path;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = DATABASE()
      AND table_name = 'proctoring_snapshots'
      AND column_name = 'content_type'
  ) THEN
    ALTER TABLE proctoring_snapshots
      ADD COLUMN content_type VARCHAR(100) NOT NULL DEFAULT 'image/jpeg' AFTER original_name;
  END IF;

  IF NOT EXISTS (
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = DATABASE()
      AND table_name = 'proctoring_snapshots'
      AND column_name = 'size_bytes'
  ) THEN
    ALTER TABLE proctoring_snapshots
      ADD COLUMN size_bytes BIGINT NOT NULL DEFAULT 0 AFTER content_type;
  END IF;
END//
DELIMITER ;

CALL ensure_proctoring_schema();
DROP PROCEDURE ensure_proctoring_schema;
