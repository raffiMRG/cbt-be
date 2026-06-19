CREATE TABLE schools (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  name VARCHAR(160) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE roles (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  code VARCHAR(40) NOT NULL UNIQUE,
  name VARCHAR(80) NOT NULL
);

CREATE TABLE users (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  school_id BIGINT NULL,
  role_id BIGINT NOT NULL,
  username VARCHAR(80) NOT NULL UNIQUE,
  name VARCHAR(160) NOT NULL,
  email VARCHAR(160) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (school_id) REFERENCES schools(id),
  FOREIGN KEY (role_id) REFERENCES roles(id)
);

CREATE TABLE subjects (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  code VARCHAR(40) NOT NULL UNIQUE,
  name VARCHAR(120) NOT NULL
);

CREATE TABLE teachers (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL UNIQUE,
  employee_no VARCHAR(60) NULL,
  FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE classes (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  school_id BIGINT NOT NULL,
  name VARCHAR(80) NOT NULL,
  level VARCHAR(40) NOT NULL,
  FOREIGN KEY (school_id) REFERENCES schools(id)
);

CREATE TABLE teacher_subjects (
  teacher_id BIGINT NOT NULL,
  subject_id BIGINT NOT NULL,
  PRIMARY KEY (teacher_id, subject_id),
  FOREIGN KEY (teacher_id) REFERENCES teachers(id),
  FOREIGN KEY (subject_id) REFERENCES subjects(id)
);

CREATE TABLE students (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NOT NULL UNIQUE,
  class_id BIGINT NOT NULL,
  nis VARCHAR(60) NOT NULL UNIQUE,
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (class_id) REFERENCES classes(id)
);

CREATE TABLE exams (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  subject_id BIGINT NOT NULL,
  class_id BIGINT NOT NULL,
  creator_teacher_id BIGINT NOT NULL,
  title VARCHAR(180) NOT NULL,
  duration_minutes INT NOT NULL,
  passing_score INT NOT NULL,
  max_attempts INT NOT NULL DEFAULT 1,
  token VARCHAR(40) NOT NULL,
  randomize_questions BOOLEAN NOT NULL DEFAULT TRUE,
  randomize_options BOOLEAN NOT NULL DEFAULT TRUE,
  status VARCHAR(40) NOT NULL DEFAULT 'draft',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (subject_id) REFERENCES subjects(id),
  FOREIGN KEY (class_id) REFERENCES classes(id),
  FOREIGN KEY (creator_teacher_id) REFERENCES teachers(id)
);

CREATE TABLE exam_schedules (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  exam_id BIGINT NOT NULL,
  starts_at DATETIME NOT NULL,
  ends_at DATETIME NOT NULL,
  FOREIGN KEY (exam_id) REFERENCES exams(id)
);

CREATE TABLE exam_proctors (
  exam_id BIGINT NOT NULL,
  teacher_id BIGINT NOT NULL,
  PRIMARY KEY (exam_id, teacher_id),
  FOREIGN KEY (exam_id) REFERENCES exams(id),
  FOREIGN KEY (teacher_id) REFERENCES teachers(id)
);

CREATE TABLE questions (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  subject_id BIGINT NOT NULL,
  type VARCHAR(40) NOT NULL,
  text TEXT NOT NULL,
  answer TEXT NULL,
  created_by BIGINT NOT NULL,
  FOREIGN KEY (subject_id) REFERENCES subjects(id),
  FOREIGN KEY (created_by) REFERENCES teachers(id)
);

CREATE TABLE question_options (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  question_id BIGINT NOT NULL,
  label VARCHAR(10) NOT NULL,
  text TEXT NOT NULL,
  is_correct BOOLEAN NOT NULL DEFAULT FALSE,
  FOREIGN KEY (question_id) REFERENCES questions(id)
);

CREATE TABLE exam_participants (
  exam_id BIGINT NOT NULL,
  student_id BIGINT NOT NULL,
  PRIMARY KEY (exam_id, student_id),
  FOREIGN KEY (exam_id) REFERENCES exams(id),
  FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE TABLE exam_sessions (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  exam_id BIGINT NOT NULL,
  student_id BIGINT NOT NULL,
  status VARCHAR(40) NOT NULL,
  started_at DATETIME NULL,
  submitted_at DATETIME NULL,
  locked_at DATETIME NULL,
  FOREIGN KEY (exam_id) REFERENCES exams(id),
  FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE TABLE student_answers (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  question_id BIGINT NOT NULL,
  answer TEXT NULL,
  is_doubtful BOOLEAN NOT NULL DEFAULT FALSE,
  saved_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id),
  FOREIGN KEY (question_id) REFERENCES questions(id)
);

CREATE TABLE violations (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  type VARCHAR(80) NOT NULL,
  message TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id)
);

CREATE TABLE warnings (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  teacher_id BIGINT NOT NULL,
  message TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id),
  FOREIGN KEY (teacher_id) REFERENCES teachers(id)
);

CREATE TABLE scores (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL UNIQUE,
  objective_score DECIMAL(5,2) NOT NULL DEFAULT 0,
  essay_score DECIMAL(5,2) NOT NULL DEFAULT 0,
  final_score DECIMAL(5,2) NOT NULL DEFAULT 0,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id)
);

CREATE TABLE proctoring_snapshots (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  session_id BIGINT NOT NULL,
  file_path VARCHAR(255) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (session_id) REFERENCES exam_sessions(id)
);

CREATE TABLE audit_logs (
  id BIGINT PRIMARY KEY AUTO_INCREMENT,
  user_id BIGINT NULL,
  action VARCHAR(120) NOT NULL,
  payload JSON NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  FOREIGN KEY (user_id) REFERENCES users(id)
);

INSERT INTO roles (code, name) VALUES
  ('admin', 'Admin'),
  ('guru', 'Guru'),
  ('siswa', 'Siswa'),
  ('kepala_sekolah', 'Kepala Sekolah');

INSERT INTO schools (id, name) VALUES
  (1, 'SMK NUSA BANGSA');

INSERT INTO users (id, school_id, role_id, username, name, email, password_hash, is_active) VALUES
  (1, 1, 1, 'admin', 'Admin CBT', 'admin@example.test', 'sha256$12000$admin-seed$113a31a69acfe6a52f1dab98f0baed1a6ab40baf8f724efbb4f59edf065d4bb6', TRUE),
  (2, 1, 2, 'guru', 'Budi Santoso', 'budi@example.test', 'sha256$12000$guru-seed$b7637f931dbe3c443b31f4c6d3937586849e28bf78369c01e4f96c55cb7e1b6e', TRUE),
  (3, 1, 3, 'siswa', 'Andi Pratama', 'andi@example.test', 'sha256$12000$siswa-seed$ed0a1f0fcb9d3db48f5e0db6515d440f2b6694f3035fe9c6cf66428de75dd426', TRUE),
  (4, 1, 4, 'kepsek', 'Kepala Sekolah', 'kepsek@example.test', 'sha256$12000$kepsek-seed$5664de92b8608c06c02d7bd1fdb18e02d64a88c47f51495805157b9f9774741b', TRUE);

INSERT INTO subjects (id, code, name) VALUES
  (1, 'MTK', 'Matematika'),
  (2, 'BIN', 'Bahasa Indonesia'),
  (3, 'IPA', 'Ilmu Pengetahuan Alam');

INSERT INTO teachers (id, user_id, employee_no) VALUES
  (1, 2, 'G-001');

INSERT INTO classes (id, school_id, name, level) VALUES
  (1, 1, 'IX-A', '9');

INSERT INTO teacher_subjects (teacher_id, subject_id) VALUES
  (1, 1);

INSERT INTO students (id, user_id, class_id, nis) VALUES
  (1, 3, 1, '2026001');
