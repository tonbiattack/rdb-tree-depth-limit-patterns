package pattern3

import (
	"testing"

	"github.com/tonbiattack/rdb-tree-depth-limit-patterns/internal/testdb"
)

func TestPattern3_AllowsRootAndChildWithConsistentDepth(t *testing.T) {
	t.Run("整合したdepthならルートと子は作成できる", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern3.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (NULL, 0, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, err := rootResult.LastInsertId()
		if err != nil {
			t.Fatalf("root ID取得に失敗しました: %v", err)
		}

		_, err = db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 1, 'child')", rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
	})
}

func TestPattern3_RejectsGrandchildByDepthCheck(t *testing.T) {
	t.Run("depthチェックで孫は拒否される", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern3.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (NULL, 0, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, _ := rootResult.LastInsertId()

		childResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 1, 'child')", rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
		childID, _ := childResult.LastInsertId()

		_, err = db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 2, 'grandchild')", childID)
		if err == nil {
			t.Fatal("depth <= 1 の制約違反を期待しましたが成功してしまいました")
		}
	})
}

func TestPattern3_RejectsInconsistentDepthEvenWithinRange(t *testing.T) {
	t.Run("範囲内depthでも親子整合が崩れると拒否される", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern3.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (NULL, 0, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, _ := rootResult.LastInsertId()

		childResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 1, 'child')", rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
		childID, _ := childResult.LastInsertId()

		// depth=1 は CHECK 的には通る値だが、parent.depth+1 を満たさないため trigger で拒否する
		_, err = db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 1, 'invalid-grandchild')", childID)
		if err == nil {
			t.Fatal("trigger違反を期待しましたが成功してしまいました")
		}
	})
}

func TestPattern3_RejectsInconsistentUpdateEvenWithinRange(t *testing.T) {
	t.Run("範囲内depthへの更新でも親子整合が崩れると拒否される", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern3.sql")

		rootResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (NULL, 0, 'root')")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		rootID, err := rootResult.LastInsertId()
		if err != nil {
			t.Fatalf("root ID取得に失敗しました: %v", err)
		}

		childResult, err := db.Exec("INSERT INTO tasks_p3(parent_id, depth, title) VALUES (?, 1, 'child')", rootID)
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
		childID, err := childResult.LastInsertId()
		if err != nil {
			t.Fatalf("child ID取得に失敗しました: %v", err)
		}

		_, err = db.Exec("UPDATE tasks_p3 SET depth = 0 WHERE id = ?", childID)
		if err == nil {
			t.Fatal("trigger違反を期待しましたが更新に成功してしまいました")
		}
	})
}
