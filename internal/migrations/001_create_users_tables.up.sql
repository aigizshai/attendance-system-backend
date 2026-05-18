-- Таблица пользователей
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('student', 'teacher', 'admin')),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Таблица групп
CREATE TABLE groups (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    specialization VARCHAR(255)
);

-- Таблица студентов
CREATE TABLE students (
    id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    student_card VARCHAR(50) UNIQUE NOT NULL,
    group_id INT NOT NULL REFERENCES groups(id),
    enrollment_year INT
);

-- Таблица преподавателей
CREATE TABLE teachers (
    id INT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    department VARCHAR(255)
);

-- Таблица устройств
CREATE TABLE devices (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fingerprint_hash VARCHAR(255) NOT NULL,
    device_type VARCHAR(50),
    first_seen TIMESTAMP DEFAULT NOW(),
    last_seen TIMESTAMP,
    confirmed BOOLEAN DEFAULT FALSE,
    UNIQUE(user_id, fingerprint_hash)
);

-- Таблица истории входов
CREATE TABLE login_history (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fingerprint_hash VARCHAR(255),
    login_time TIMESTAMP DEFAULT NOW(),
    ip_address INET,
    success BOOLEAN NOT NULL
);

-- Таблица сессий
CREATE TABLE sessions (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) UNIQUE NOT NULL,
    fingerprint_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL,
    active BOOLEAN DEFAULT TRUE
);

-- Индексы для производительности
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_devices_user_id ON devices(user_id);
CREATE INDEX idx_login_history_user_time ON login_history(user_id, login_time);
CREATE INDEX idx_sessions_token_hash ON sessions(token_hash);
CREATE INDEX idx_sessions_user_active ON sessions(user_id, active);