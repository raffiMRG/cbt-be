SET @username_col_exists = (
  SELECT COUNT(*)
  FROM information_schema.columns
  WHERE table_schema = DATABASE()
    AND table_name = 'users'
    AND column_name = 'username'
);

SET @add_username_sql = IF(
  @username_col_exists = 0,
  'ALTER TABLE users ADD COLUMN username VARCHAR(80) NULL AFTER role_id',
  'SELECT 1'
);

PREPARE add_username_stmt FROM @add_username_sql;
EXECUTE add_username_stmt;
DEALLOCATE PREPARE add_username_stmt;

INSERT INTO roles (id, code, name) VALUES
  (1, 'admin', 'Admin'),
  (2, 'guru', 'Guru'),
  (3, 'siswa', 'Siswa'),
  (4, 'kepala_sekolah', 'Kepala Sekolah')
ON DUPLICATE KEY UPDATE
  code = VALUES(code),
  name = VALUES(name);

INSERT INTO schools (id, name) VALUES
  (1, 'SMK NUSA BANGSA')
ON DUPLICATE KEY UPDATE
  name = VALUES(name);

UPDATE users
SET username = SUBSTRING_INDEX(email, '@', 1)
WHERE username IS NULL OR username = '';

INSERT INTO users (id, school_id, role_id, username, name, email, password_hash, is_active) VALUES
  (1, 1, 1, 'admin', 'Admin CBT', 'admin@example.test', 'sha256$12000$admin-seed$113a31a69acfe6a52f1dab98f0baed1a6ab40baf8f724efbb4f59edf065d4bb6', TRUE),
  (2, 1, 2, 'guru', 'Budi Santoso', 'budi@example.test', 'sha256$12000$guru-seed$b7637f931dbe3c443b31f4c6d3937586849e28bf78369c01e4f96c55cb7e1b6e', TRUE),
  (3, 1, 3, 'siswa', 'Andi Pratama', 'andi@example.test', 'sha256$12000$siswa-seed$ed0a1f0fcb9d3db48f5e0db6515d440f2b6694f3035fe9c6cf66428de75dd426', TRUE),
  (4, 1, 4, 'kepsek', 'Kepala Sekolah', 'kepsek@example.test', 'sha256$12000$kepsek-seed$5664de92b8608c06c02d7bd1fdb18e02d64a88c47f51495805157b9f9774741b', TRUE)
ON DUPLICATE KEY UPDATE
  school_id = VALUES(school_id),
  role_id = VALUES(role_id),
  username = VALUES(username),
  name = VALUES(name),
  email = VALUES(email),
  password_hash = VALUES(password_hash),
  is_active = VALUES(is_active);

UPDATE users
SET username = 'admin',
    password_hash = 'sha256$12000$admin-seed$113a31a69acfe6a52f1dab98f0baed1a6ab40baf8f724efbb4f59edf065d4bb6',
    is_active = TRUE
WHERE email = 'admin@example.test';

UPDATE users
SET username = 'guru',
    password_hash = 'sha256$12000$guru-seed$b7637f931dbe3c443b31f4c6d3937586849e28bf78369c01e4f96c55cb7e1b6e',
    is_active = TRUE
WHERE email = 'budi@example.test';

UPDATE users
SET username = 'siswa',
    password_hash = 'sha256$12000$siswa-seed$ed0a1f0fcb9d3db48f5e0db6515d440f2b6694f3035fe9c6cf66428de75dd426',
    is_active = TRUE
WHERE email = 'andi@example.test';

UPDATE users
SET username = 'kepsek',
    password_hash = 'sha256$12000$kepsek-seed$5664de92b8608c06c02d7bd1fdb18e02d64a88c47f51495805157b9f9774741b',
    is_active = TRUE
WHERE email = 'kepsek@example.test';

ALTER TABLE users
  MODIFY username VARCHAR(80) NOT NULL;

INSERT INTO subjects (id, code, name) VALUES
  (1, 'MTK', 'Matematika'),
  (2, 'BIN', 'Bahasa Indonesia'),
  (3, 'IPA', 'Ilmu Pengetahuan Alam')
ON DUPLICATE KEY UPDATE
  code = VALUES(code),
  name = VALUES(name);

INSERT INTO teachers (id, user_id, employee_no) VALUES
  (1, 2, 'G-001')
ON DUPLICATE KEY UPDATE
  user_id = VALUES(user_id),
  employee_no = VALUES(employee_no);

INSERT INTO classes (id, school_id, name, level) VALUES
  (1, 1, 'IX-A', '9')
ON DUPLICATE KEY UPDATE
  school_id = VALUES(school_id),
  name = VALUES(name),
  level = VALUES(level);

INSERT INTO teacher_subjects (teacher_id, subject_id) VALUES
  (1, 1)
ON DUPLICATE KEY UPDATE
  subject_id = VALUES(subject_id);

INSERT INTO students (id, user_id, class_id, nis) VALUES
  (1, 3, 1, '2026001')
ON DUPLICATE KEY UPDATE
  user_id = VALUES(user_id),
  class_id = VALUES(class_id),
  nis = VALUES(nis);
