DROP TRIGGER IF EXISTS tasks_p3_before_insert;
DROP TRIGGER IF EXISTS tasks_p3_before_update;
DROP TABLE IF EXISTS tasks_p3;

CREATE TABLE tasks_p3 (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    parent_id BIGINT NULL,
    depth INT NOT NULL,
    title VARCHAR(255) NOT NULL,
    CONSTRAINT fk_tasks_p3_parent FOREIGN KEY (parent_id) REFERENCES tasks_p3(id),
    CONSTRAINT chk_depth_range CHECK (depth BETWEEN 0 AND 1)
);

DELIMITER $$

CREATE TRIGGER tasks_p3_before_insert
BEFORE INSERT ON tasks_p3
FOR EACH ROW
BEGIN
    DECLARE parent_depth INT;

    IF NEW.parent_id IS NULL THEN
        IF NEW.depth <> 0 THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'root depth must be 0';
        END IF;
    ELSE
        SELECT depth INTO parent_depth
          FROM tasks_p3
                 WHERE id = NEW.parent_id;

        IF parent_depth IS NULL THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'parent not found';
        END IF;

        IF NEW.depth <> parent_depth + 1 THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'depth must be parent.depth + 1';
        END IF;
    END IF;
END $$

CREATE TRIGGER tasks_p3_before_update
BEFORE UPDATE ON tasks_p3
FOR EACH ROW
BEGIN
    DECLARE parent_depth INT;

    IF NEW.parent_id IS NULL THEN
        IF NEW.depth <> 0 THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'root depth must be 0';
        END IF;
    ELSE
        SELECT depth INTO parent_depth
          FROM tasks_p3
                 WHERE id = NEW.parent_id;

        IF parent_depth IS NULL THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'parent not found';
        END IF;

        IF NEW.depth <> parent_depth + 1 THEN
            SIGNAL SQLSTATE '45000' SET MESSAGE_TEXT = 'depth must be parent.depth + 1';
        END IF;
    END IF;
END $$

DELIMITER ;
