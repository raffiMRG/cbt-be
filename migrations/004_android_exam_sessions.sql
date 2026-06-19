CREATE TABLE IF NOT EXISTS exam_questions (
  exam_id BIGINT NOT NULL,
  question_id BIGINT NOT NULL,
  position INT NOT NULL DEFAULT 0,
  PRIMARY KEY (exam_id, question_id),
  FOREIGN KEY (exam_id) REFERENCES exams(id) ON DELETE CASCADE,
  FOREIGN KEY (question_id) REFERENCES questions(id)
);

INSERT IGNORE INTO exam_questions (exam_id, question_id, position)
SELECT e.id, q.id, q.id
FROM exams e
JOIN questions q ON q.subject_id = e.subject_id;

ALTER TABLE student_answers
  ADD UNIQUE KEY uq_student_answers_session_question (session_id, question_id);

CREATE TABLE IF NOT EXISTS exam_logs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  event VARCHAR(80) NOT NULL,
  payload JSON NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id)
);

UPDATE exam_schedules SET starts_at = DATE_SUB(NOW(), INTERVAL 1 HOUR), ends_at = DATE_ADD(NOW(), INTERVAL 4 HOUR) WHERE exam_id = 1;
