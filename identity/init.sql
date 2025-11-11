USE identity_db;

CREATE TABLE Role (
                      id INT AUTO_INCREMENT PRIMARY KEY,
                      title VARCHAR(50) NOT NULL UNIQUE,
                      description TEXT
);

CREATE TABLE User (
                      id INT AUTO_INCREMENT PRIMARY KEY,
                      username VARCHAR(50) NOT NULL UNIQUE,
                      firstname VARCHAR(50),
                      lastname VARCHAR(50),
                      Phonenumber VARCHAR(15),
                      password VARCHAR(255) NOT NULL,
                      createdatetime DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE UserRole (
                          userid INT NOT NULL,
                          roleId INT NOT NULL,
                          PRIMARY KEY (userid, roleId),
                          FOREIGN KEY (userid) REFERENCES User(id) ON DELETE CASCADE,
                          FOREIGN KEY (roleId) REFERENCES Role(id) ON DELETE CASCADE
);

-- داده‌های اولیه (اختیاری)
INSERT INTO Role (title, description) VALUES
                                          ('admin', 'Administrator with full access'),
                                          ('customer', 'Regular customer'),
                                          ('seller', 'Seller managing products');