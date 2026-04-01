DROP TABLE IF EXISTS tasks_p1;

CREATE TABLE tasks_p1 (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    parent_id BIGINT NULL,
    title VARCHAR(255) NOT NULL,
    CONSTRAINT fk_tasks_p1_parent FOREIGN KEY (parent_id) REFERENCES tasks_p1(id)
);
