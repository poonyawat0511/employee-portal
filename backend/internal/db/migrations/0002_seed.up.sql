-- Demo password for all seed employees: Passw0rd!  (bcrypt cost 10)
-- Contact values below must stay in sync with internal/testutil/db.go constants.
INSERT INTO employees (code, password_hash, first_name, last_name, phone, email, address) VALUES
('EMP001', '$2a$10$TCDuvbswhLQNuKRPat5eZufpi.4HRvcI2T6lBSqKO/pehGVYO.9em', 'Somchai', 'Jaidee', '0812345678', 'somchai.jaidee@example.com', '123 Sukhumvit Rd, Bangkok 10110'),
('EMP002', '$2a$10$TCDuvbswhLQNuKRPat5eZufpi.4HRvcI2T6lBSqKO/pehGVYO.9em', 'Suda',    'Rakdee',  '0823456789', 'suda.rakdee@example.com',    '45 Nimman Rd, Chiang Mai 50200'),
('EMP003', '$2a$10$TCDuvbswhLQNuKRPat5eZufpi.4HRvcI2T6lBSqKO/pehGVYO.9em', 'Anan',    'Meesuk',  '0834567890', 'anan.meesuk@example.com',    '8 Beach Rd, Phuket 83100');
