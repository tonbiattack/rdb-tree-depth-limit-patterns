DROP TABLE IF EXISTS tasks_p2;

CREATE TABLE tasks_p2 (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    root_id BIGINT NULL,
    parent_id BIGINT NULL,
    title VARCHAR(255) NOT NULL,
    CONSTRAINT fk_tasks_p2_root FOREIGN KEY (root_id) REFERENCES tasks_p2(id),
    CONSTRAINT fk_tasks_p2_parent FOREIGN KEY (parent_id) REFERENCES tasks_p2(id),
    CONSTRAINT chk_two_level_shape CHECK (
        (parent_id IS NULL AND root_id IS NULL)
        OR
        (parent_id IS NOT NULL AND root_id IS NOT NULL AND parent_id = root_id)
    )
);
