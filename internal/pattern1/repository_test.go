package pattern1

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/tonbiattack/rdb-tree-depth-limit-patterns/internal/testdb"
)

func TestRepository_Create_AllowsRootAndChild(t *testing.T) {
	t.Run("ルートと子は作成できる", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern1.sql")

		repo := NewRepository(db)
		ctx := context.Background()

		rootID, err := repo.Create(ctx, sql.NullInt64{}, "root")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}

		_, err = repo.Create(ctx, sql.NullInt64{Valid: true, Int64: rootID}, "child")
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}
	})
}

func TestRepository_Create_RejectsGrandchild(t *testing.T) {
	t.Run("孫は作成できない", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern1.sql")

		repo := NewRepository(db)
		ctx := context.Background()

		rootID, err := repo.Create(ctx, sql.NullInt64{}, "root")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}
		childID, err := repo.Create(ctx, sql.NullInt64{Valid: true, Int64: rootID}, "child")
		if err != nil {
			t.Fatalf("child作成に失敗しました: %v", err)
		}

		_, err = repo.Create(ctx, sql.NullInt64{Valid: true, Int64: childID}, "grandchild")
		if !errors.Is(err, ErrDepthLimitExceeded) {
			t.Fatalf("ErrDepthLimitExceededを期待しましたが err=%v", err)
		}
	})
}

func TestRepository_Create_WaitsForParentLock(t *testing.T) {
	t.Run("親行ロック中は作成が待機し解放後に成功する", func(t *testing.T) {
		db := testdb.Open(t)
		t.Cleanup(func() { _ = db.Close() })
		testdb.ApplySchema(t, db, "pattern1.sql")

		repo := NewRepository(db)
		ctx := context.Background()

		rootID, err := repo.Create(ctx, sql.NullInt64{}, "root")
		if err != nil {
			t.Fatalf("root作成に失敗しました: %v", err)
		}

		lockTx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("ロック用トランザクション開始に失敗しました: %v", err)
		}
		defer func() { _ = lockTx.Rollback() }()

		var parentID sql.NullInt64
		err = lockTx.QueryRowContext(ctx, "SELECT parent_id FROM tasks_p1 WHERE id = ? FOR UPDATE", rootID).Scan(&parentID)
		if err != nil {
			t.Fatalf("親行ロックに失敗しました: %v", err)
		}

		resultCh := make(chan error, 1)
		go func() {
			_, createErr := repo.Create(ctx, sql.NullInt64{Valid: true, Int64: rootID}, "child")
			resultCh <- createErr
		}()

		select {
		case err := <-resultCh:
			t.Fatalf("親行ロック中は待機する想定でしたが早期に完了しました: %v", err)
		case <-time.After(300 * time.Millisecond):
		}

		if err := lockTx.Rollback(); err != nil {
			t.Fatalf("ロック用トランザクションの終了に失敗しました: %v", err)
		}

		select {
		case err := <-resultCh:
			if err != nil {
				t.Fatalf("ロック解放後のchild作成に失敗しました: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("ロック解放後もchild作成が完了しませんでした")
		}
	})
}
