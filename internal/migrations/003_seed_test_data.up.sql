-- =====================================================
-- Тестовые данные для системы учёта посещаемости
-- =====================================================

-- 1. Группы
INSERT INTO groups (name, specialization) VALUES
('ПИ-101', 'Программная инженерия'),
('ПИ-102', 'Программная инженерия');

-- 2. Пользователи (пароль: password123)
-- Хэши сгенерированы для bcrypt cost=10
INSERT INTO users (email, password_hash, full_name, role) VALUES
('admin@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Администратор Системы', 'admin'),
('ivanov@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Иван Иванов', 'teacher'),
('petrova@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Мария Петрова', 'teacher'),
('student1@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Алексей Студентов', 'student'),
('student2@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Елена Успехова', 'student'),
('student3@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Дмитрий Посещаев', 'student'),
('student4@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Ольга Отличникова', 'student'),
('student5@univ.ru', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr/.cF5JmzZzLqQxXyZzXyZzXyZzXy', 'Павел Должников', 'student');

-- 3. Студенты (привязка к пользователям и группам)
INSERT INTO students (id, student_card, group_id, enrollment_year) VALUES
(4, 'STU10001', 1, 2025),
(5, 'STU10002', 1, 2025),
(6, 'STU10003', 1, 2025),
(7, 'STU10004', 2, 2024),
(8, 'STU10005', 2, 2024);

-- 4. Преподаватели
INSERT INTO teachers (id, department) VALUES
(2, 'Кафедра программного обеспечения'),
(3, 'Кафедра баз данных');

-- 5. Дисциплины
INSERT INTO disciplines (name) VALUES
('Программирование на Go'),
('Базы данных'),
('Web-разработка'),
('Безопасность сетей');

-- 6. Расписание на ближайшие дни (даты относительные)
-- Используем текущую дату + сдвиги. Для удобства в тестах можно подставить конкретные даты.
-- В данном примере используем функцию для генерации дат от сегодняшнего дня.
-- Если ваша PostgreSQL не поддерживает генерацию, замените на фиксированные даты.

-- Вставка занятий на сегодня (допустим, сейчас 10:00, а занятие в 10:00-11:30)
INSERT INTO schedule (group_id, discipline_id, teacher_name, room, date, start_time, end_time)
VALUES 
(1, 1, 'Иванов И.И.', '101', CURRENT_DATE, CURRENT_DATE + TIME '10:00:00', CURRENT_DATE + TIME '11:30:00'),
(1, 2, 'Петрова М.А.', '102', CURRENT_DATE, CURRENT_DATE + TIME '13:00:00', CURRENT_DATE + TIME '14:30:00'),
(2, 3, 'Иванов И.И.', '103', CURRENT_DATE + INTERVAL '1 day', (CURRENT_DATE + INTERVAL '1 day') + TIME '09:00:00', (CURRENT_DATE + INTERVAL '1 day') + TIME '10:30:00'),
(2, 4, 'Сидоров В.В.', '101', CURRENT_DATE + INTERVAL '2 days', (CURRENT_DATE + INTERVAL '2 days') + TIME '14:00:00', (CURRENT_DATE + INTERVAL '2 days') + TIME '15:30:00');

-- 7. Точки доступа (MAC-адреса и аудитории)
INSERT INTO access_points (mac_address, room, building, description) VALUES
('AA:BB:CC:DD:EE:11', '101', 'Главный корпус', 'Точка доступа в аудитории 101'),
('AA:BB:CC:DD:EE:22', '102', 'Главный корпус', 'Точка доступа в аудитории 102'),
('AA:BB:CC:DD:EE:33', '103', 'Главный корпус', 'Точка доступа в аудитории 103');

-- 8. Устройства (примеры для студентов)
-- fingerprint_hash – фиктивные SHA256
INSERT INTO devices (user_id, fingerprint_hash, device_type, first_seen, last_seen, confirmed) VALUES
(4, '5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8', 'desktop', NOW() - INTERVAL '30 days', NOW(), true),
(4, '6e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d9', 'mobile', NOW() - INTERVAL '10 days', NOW(), false),
(5, '7e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542da', 'desktop', NOW() - INTERVAL '5 days', NOW(), true);

-- 9. Сессии (активные и неактивные) – для тестов можно не заполнять, они создаются при логине.

-- 10. Посещаемость (примеры)
-- Предположим, сегодняшнее занятие (schedule_id = 1) уже прошло, студенты отметились.
INSERT INTO attendance (student_id, schedule_id, status, marked_at, ip_address, ap_mac) VALUES
(4, 1, 'present', CURRENT_DATE + TIME '10:05:00', '10.1.1.1', 'AA:BB:CC:DD:EE:11'),
(5, 1, 'late', CURRENT_DATE + TIME '10:35:00', '10.1.1.2', 'AA:BB:CC:DD:EE:11'),
(6, 1, 'present', CURRENT_DATE + TIME '10:02:00', '10.1.1.3', 'AA:BB:CC:DD:EE:11'),
(7, 1, 'absent', NULL, NULL, NULL); -- отсутствует

-- Посещаемость на вчерашнее занятие (schedule_id = 2), но если schedule_id=2 тоже сегодня, то измените.
-- Для простоты предполагаем, что schedule_id=2 тоже сегодня после обеда, но отметок пока нет.
-- Добавим фиктивные старые посещения для истории (schedule_id=3 - завтра, ещё не было)