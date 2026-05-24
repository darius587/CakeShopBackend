CREATE TABLE cakes (
                       id SERIAL PRIMARY KEY,
                       name TEXT NOT NULL,
                       description TEXT,
                       price FLOAT NOT NULL
);

CREATE TABLE customers (
                           id SERIAL PRIMARY KEY,
                           name TEXT NOT NULL,
                           email TEXT NOT NULL
);

CREATE TABLE orders (
                        id SERIAL PRIMARY KEY,
                        customer_id INT REFERENCES customers(id) ON DELETE CASCADE,
                        cake_id INT REFERENCES cakes(id) ON DELETE CASCADE,
                        quantity INT NOT NULL,
                        status TEXT DEFAULT 'pending'
);

CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       username TEXT UNIQUE NOT NULL,
                       password TEXT NOT NULL
);