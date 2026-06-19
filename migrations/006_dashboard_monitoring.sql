ALTER TABLE exam_sessions
  ADD COLUMN last_seen_at DATETIME NULL,
  ADD COLUMN is_flagged BOOLEAN NOT NULL DEFAULT FALSE;

UPDATE exam_sessions
SET last_seen_at = COALESCE(submitted_at, started_at)
WHERE last_seen_at IS NULL;

CREATE INDEX idx_exam_sessions_last_seen ON exam_sessions (last_seen_at);
CREATE INDEX idx_exam_sessions_flagged ON exam_sessions (is_flagged);
CREATE INDEX idx_exam_proctors_teacher_exam ON exam_proctors (teacher_id, exam_id);

INSERT INTO exams (subject_id,class_id,creator_teacher_id,title,duration_minutes,passing_score,max_attempts,token,randomize_questions,randomize_options,status)
SELECT 1,1,1,'Monitoring Ujian Demo',60,75,1,'MONITOR-MTK',FALSE,FALSE,'running'
WHERE NOT EXISTS (SELECT 1 FROM exams WHERE title='Monitoring Ujian Demo');

INSERT INTO exam_schedules(exam_id,starts_at,ends_at)
SELECT e.id,DATE_SUB(NOW(),INTERVAL 30 MINUTE),DATE_ADD(NOW(),INTERVAL 90 MINUTE)
FROM exams e WHERE e.title='Monitoring Ujian Demo'
AND NOT EXISTS(SELECT 1 FROM exam_schedules es WHERE es.exam_id=e.id);

INSERT IGNORE INTO exam_proctors(exam_id,teacher_id)
SELECT id,1 FROM exams WHERE title='Monitoring Ujian Demo';
INSERT IGNORE INTO exam_participants(exam_id,student_id)
SELECT id,1 FROM exams WHERE title='Monitoring Ujian Demo';
INSERT IGNORE INTO exam_questions(exam_id,question_id,position)
SELECT e.id,1,1 FROM exams e WHERE e.title='Monitoring Ujian Demo';

INSERT INTO exam_sessions(exam_id,student_id,status,started_at,locked_at,last_seen_at,is_flagged)
SELECT e.id,1,'locked',DATE_SUB(NOW(),INTERVAL 10 MINUTE),DATE_SUB(NOW(),INTERVAL 2 MINUTE),DATE_SUB(NOW(),INTERVAL 2 MINUTE),FALSE
FROM exams e WHERE e.title='Monitoring Ujian Demo'
AND NOT EXISTS(SELECT 1 FROM exam_sessions s WHERE s.exam_id=e.id AND s.student_id=1);
