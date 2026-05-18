-- Таблица дисциплин
CREATE TABLE disciplines (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

-- Таблица расписания (занятия на конкретные даты)
CREATE TABLE schedule (
    id SERIAL PRIMARY KEY,
    group_id INT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    discipline_id INT NOT NULL REFERENCES disciplines(id),
    teacher_name VARCHAR(255),
    room VARCHAR(50) NOT NULL,
    date DATE NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP NOT NULL,
    CHECK (end_time > start_time),
    UNIQUE(group_id, discipline_id, date, start_time)
);

-- Таблица посещаемости
CREATE TABLE attendance (
    id SERIAL PRIMARY KEY,
    student_id INT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    schedule_id INT NOT NULL REFERENCES schedule(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL DEFAULT 'present' CHECK (status IN ('present', 'late', 'absent')),
    marked_at TIMESTAMP DEFAULT NOW(),
    ip_address INET,
    ap_mac VARCHAR(17),
    UNIQUE(student_id, schedule_id)
);

-- Таблица импортов расписания
CREATE TABLE schedule_imports (
    id SERIAL PRIMARY KEY,
    uploaded_by INT NOT NULL REFERENCES users(id),
    filename VARCHAR(255) NOT NULL,
    import_date TIMESTAMP DEFAULT NOW(),
    records_affected INT DEFAULT 0,
    status VARCHAR(20) NOT NULL
);

-- Таблица точек доступа
CREATE TABLE access_points (
    id SERIAL PRIMARY KEY,
    mac_address VARCHAR(17) UNIQUE NOT NULL,
    room VARCHAR(50) NOT NULL,
    building VARCHAR(100),
    description TEXT
);

-- Индексы
CREATE INDEX idx_schedule_group_date ON schedule(group_id, date);
CREATE INDEX idx_schedule_room ON schedule(room);
CREATE INDEX idx_attendance_student ON attendance(student_id);
CREATE INDEX idx_attendance_schedule ON attendance(schedule_id);
CREATE INDEX idx_access_points_mac ON access_points(mac_address);