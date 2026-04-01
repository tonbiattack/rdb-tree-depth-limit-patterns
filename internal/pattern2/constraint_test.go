package pattern2

import (
	"testing"

	"github.com/tonbiattack/rdb-tree-depth-limit-patterns/internal/testdb"
)

func TestPattern2_CheckConstraint_AllowsRootAndChild(t *testing.T) {
	t.Run("CHECK制約でルートと子は作成できる", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern2.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p2(root_id, parent_id, title) VALUES (NULL, NULL, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, err := rootResult.LastInsertId()
		if err != nil {
			t.Fatalf("root ID取得に失敗しました: %v", err)
		}

		_, err = db.Exec("INSERT INTO tasks_p2(root_id, parent_id, title) VALUES (?, ?, 'child')", rootID, rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
	})
}

func TestPattern2_CheckConstraint_RejectsGrandchildShape(t *testing.T) {
	t.Run("CHECK制約で孫の形は拒否される", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern2.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p2(root_id, parent_id, title) VALUES (NULL, NULL, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, err := rootResult.LastInsertId()
		if err != nil {
			t.Fatalf("root ID取得に失敗しました: %v", err)
		}

		childResult, err := db.Exec("INSERT INTO tasks_p2(root_id, parent_id, title) VALUES (?, ?, 'child')", rootID, rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
		childID, err := childResult.LastInsertId()
		if err != nil {
			t.Fatalf("child ID取得に失敗しました: %v", err)
		}

		// 孫を表現するには parent_id=child_id になるが、この制約では parent_id=root_id を強制するため拒否される
		_, err = db.Exec(
			"INSERT INTO tasks_p2(root_id, parent_id, title) VALUES (?, ?, 'grandchild')",
			rootID,
			childID,
		)
		if err == nil {
			t.Fatal("CHECK違反を期待しましたが成功してしまいました")
		}
	})
}

func TestPattern2_RootIDOnlyWouldNotPreventGrandchild(t *testing.T) {
	t.Run("root_idのみでは孫を防げない", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })

		// 比較用に CHECK なしテーブルを作成し、root_id だけでは孫を防げないことを確認する
		_, err := db.Exec(`
DROP TABLE IF EXISTS tasks;
CREATE TABLE tasks (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    root_id BIGINT NULL,
    parent_id BIGINT NULL,
    title VARCHAR(255) NOT NULL,
    CONSTRAINT fk_tasks_root FOREIGN KEY (root_id) REFERENCES tasks(id),
    CONSTRAINT fk_tasks_parent FOREIGN KEY (parent_id) REFERENCES tasks(id)
)`)
		if err != nil {
			t.Fatalf("比較用テーブル作成に失敗しました: %v", err)
		}

		rootResult, err := db.Exec("INSERT INTO tasks(root_id, parent_id, title) VALUES (NULL, NULL, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, _ := rootResult.LastInsertId()

		childResult, err := db.Exec("INSERT INTO tasks(root_id, parent_id, title) VALUES (?, ?, 'child')", rootID, rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
		childID, _ := childResult.LastInsertId()

		// A(root=null), B(root=A,parent=A), C(root=A,parent=B) は通ってしまう
		_, err = db.Exec("INSERT INTO tasks(root_id, parent_id, title) VALUES (?, ?, 'grandchild')", rootID, childID)
		if err != nil {
			t.Fatalf("root_idだけの設計で孫が通ることを期待しましたが err=%v", err)
		}

		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
			t.Fatalf("件数取得に失敗しました: %v", err)
		}
		if count != 3 {
			t.Fatalf("3件を期待しましたが %d 件でした", count)
		}
	})
}
