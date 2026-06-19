CREATE TABLE IF NOT EXISTS essay_reviews (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  student_answer_id BIGINT NOT NULL UNIQUE,
  teacher_id BIGINT NOT NULL,
  score DECIMAL(6,2) NOT NULL,
  max_score DECIMAL(6,2) NOT NULL DEFAULT 100,
  note TEXT NULL,
  reviewed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (student_answer_id) REFERENCES student_answers(id) ON DELETE CASCADE,
  FOREIGN KEY (teacher_id) REFERENCES teachers(id)
);

ALTER TABLE scores
  ADD COLUMN is_final BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_exam_sessions_exam_status ON exam_sessions (exam_id, status);
CREATE INDEX idx_student_answers_question ON student_answers (question_id);

INSERT INTO questions (subject_id, type, text, answer, created_by)
SELECT 1, 'essay', 'Jelaskan langkah penyelesaian persamaan 2x + 4 = 12.', '', 1
WHERE NOT EXISTS (
  SELECT 1 FROM questions WHERE text = 'Jelaskan langkah penyelesaian persamaan 2x + 4 = 12.'
);

INSERT INTO exams (subject_id, class_id, creator_teacher_id, title, duration_minutes, passing_score, max_attempts, token, randomize_questions, randomize_options, status)
SELECT 1, 1, 1, 'Ujian Campuran Matematika Demo', 60, 75, 1, 'ESSAY-MTK', FALSE, FALSE, 'finished'
WHERE NOT EXISTS (SELECT 1 FROM exams WHERE title = 'Ujian Campuran Matematika Demo');

INSERT INTO exam_schedules (exam_id, starts_at, ends_at)
SELECT e.id, DATE_SUB(NOW(), INTERVAL 2 HOUR), DATE_SUB(NOW(), INTERVAL 1 HOUR)
FROM exams e
WHERE e.title = 'Ujian Campuran Matematika Demo'
  AND NOT EXISTS (SELECT 1 FROM exam_schedules es WHERE es.exam_id = e.id);

INSERT IGNORE INTO exam_proctors (exam_id, teacher_id)
SELECT id, 1 FROM exams WHERE title = 'Ujian Campuran Matematika Demo';

INSERT IGNORE INTO exam_participants (exam_id, student_id)
SELECT e.id, 1 FROM exams e WHERE e.title = 'Ujian Campuran Matematika Demo';

INSERT IGNORE INTO exam_questions (exam_id, question_id, position)
SELECT e.id, q.id, CASE WHEN q.type = 'multiple_choice' THEN 1 ELSE 2 END
FROM exams e
JOIN questions q ON q.id = 1 OR q.text = 'Jelaskan langkah penyelesaian persamaan 2x + 4 = 12.'
WHERE e.title = 'Ujian Campuran Matematika Demo';

INSERT INTO exam_sessions (exam_id, student_id, status, started_at, submitted_at)
SELECT e.id, 1, 'submitted', DATE_SUB(NOW(), INTERVAL 110 MINUTE), DATE_SUB(NOW(), INTERVAL 70 MINUTE)
FROM exams e
WHERE e.title = 'Ujian Campuran Matematika Demo'
  AND NOT EXISTS (SELECT 1 FROM exam_sessions sess WHERE sess.exam_id = e.id AND sess.student_id = 1);

INSERT IGNORE INTO student_answers (session_id, question_id, answer, is_doubtful)
SELECT sess.id, q.id,
       CASE WHEN q.type = 'multiple_choice' THEN 'B' ELSE '2x + 4 = 12, kurangi 4 menjadi 2x = 8, lalu bagi 2 sehingga x = 4.' END,
       FALSE
FROM exam_sessions sess
JOIN exams e ON e.id = sess.exam_id AND e.title = 'Ujian Campuran Matematika Demo'
JOIN exam_questions eq ON eq.exam_id = e.id
JOIN questions q ON q.id = eq.question_id;
