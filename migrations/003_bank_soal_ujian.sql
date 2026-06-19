CREATE TABLE IF NOT EXISTS question_imports (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  filename VARCHAR(255) NULL,
  imported_count INT NOT NULL DEFAULT 0,
  failed_count INT NOT NULL DEFAULT 0,
  error_log TEXT NULL,
  created_by BIGINT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (created_by) REFERENCES teachers(id)
);

INSERT INTO questions (id, subject_id, type, text, answer, created_by)
SELECT 1, 1, 'multiple_choice', 'Hasil dari 12 x 8 adalah ...', 'B', 1
WHERE NOT EXISTS (SELECT 1 FROM questions WHERE id = 1);

INSERT INTO question_options (question_id, label, text, is_correct)
SELECT 1, 'A', '86', FALSE
WHERE NOT EXISTS (SELECT 1 FROM question_options WHERE question_id = 1 AND label = 'A');

INSERT INTO question_options (question_id, label, text, is_correct)
SELECT 1, 'B', '96', TRUE
WHERE NOT EXISTS (SELECT 1 FROM question_options WHERE question_id = 1 AND label = 'B');

INSERT INTO question_options (question_id, label, text, is_correct)
SELECT 1, 'C', '108', FALSE
WHERE NOT EXISTS (SELECT 1 FROM question_options WHERE question_id = 1 AND label = 'C');

INSERT INTO question_options (question_id, label, text, is_correct)
SELECT 1, 'D', '128', FALSE
WHERE NOT EXISTS (SELECT 1 FROM question_options WHERE question_id = 1 AND label = 'D');

INSERT INTO questions (id, subject_id, type, text, answer, created_by)
SELECT 2, 2, 'essay', 'Jelaskan unsur utama dalam teks eksposisi.', '', 1
WHERE NOT EXISTS (SELECT 1 FROM questions WHERE id = 2);
