-- Удаляем тестовые данные в обратном порядке
DELETE FROM attendance WHERE student_id IN (4,5,6,7,8);
DELETE FROM devices WHERE user_id IN (4,5);
DELETE FROM schedule WHERE group_id IN (1,2);
DELETE FROM access_points WHERE mac_address IN ('AA:BB:CC:DD:EE:11','AA:BB:CC:DD:EE:22','AA:BB:CC:DD:EE:33');
DELETE FROM disciplines WHERE name IN ('Программирование на Go','Базы данных','Web-разработка','Безопасность сетей');
DELETE FROM teachers WHERE id IN (2,3);
DELETE FROM students WHERE id IN (4,5,6,7,8);
DELETE FROM users WHERE id IN (2,3,4,5,6,7,8);
DELETE FROM groups WHERE name IN ('ПИ-101','ПИ-102');