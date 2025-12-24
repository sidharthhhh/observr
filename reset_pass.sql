-- Reset passwords for Admin (sidharth) and Smarden (vishal) users
-- Hash for 'admin123': $2a$10$ygKbuEbBVezRJ6gExGyOJOyw8ByEjb1A2uZ0cxxOsS6ML72TUnMSO
-- Hash for 'password123': $2a$10$9E7C3lXZ0POWy3sM8dty8e919i8adUJ/R8n9VVKojn8UfBCDfp3gC

UPDATE users 
SET password_hash = '$2a$10$ygKbuEbBVezRJ6gExGyOJOyw8ByEjb1A2uZ0cxxOsS6ML72TUnMSO' 
WHERE email = 'sidharth@smarden.in';

UPDATE users 
SET password_hash = '$2a$10$9E7C3lXZ0POWy3sM8dty8e919i8adUJ/R8n9VVKojn8UfBCDfp3gC' 
WHERE email = 'vishal@smarden.in';
