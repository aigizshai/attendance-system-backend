-- Добавляем колонку teacher_id в schedule
ALTER TABLE schedule ADD COLUMN teacher_id INT REFERENCES teachers(id);
-- Создаём индекс
CREATE INDEX idx_schedule_teacher_id ON schedule(teacher_id);

-- Обновляем существующие записи (для тестовых данных)
UPDATE schedule SET teacher_id = 2 WHERE teacher_name LIKE '%Иванов%';
UPDATE schedule SET teacher_id = 3 WHERE teacher_name LIKE '%Петрова%';

