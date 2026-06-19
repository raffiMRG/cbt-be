INSERT INTO exam_questions (exam_id, question_id, position)
SELECT e.id, q.id, ROW_NUMBER() OVER (PARTITION BY e.id ORDER BY q.id)
FROM exams e
JOIN questions q ON q.subject_id = e.subject_id
WHERE NOT EXISTS (
  SELECT 1
  FROM exam_questions eq
  WHERE eq.exam_id = e.id
)
ON DUPLICATE KEY UPDATE position = VALUES(position);
