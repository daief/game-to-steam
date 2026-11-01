package ui

import (
	"context"
	"fmt"

	service "game-to-steam/internal/app"
	"game-to-steam/internal/model"
)

type importArtworkTask struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func (a *app) cancelImportedArtwork(id string) {
	if task := a.importArtTasks[id]; task != nil {
		task.cancel()
	}
}

func (a *app) beginImport() {
	if a.busy || len(a.imports) == 0 {
		return
	}
	if a.importNeedsLogin() {
		a.page, a.epicAuthOpen = "设置", true
		return
	}
	for i := range a.imports {
		a.imports[i].Game.ForceEpic = true
	}
	a.importIndex = 0
	a.nextAdoption()
}

func (a *app) importNeedsLogin() bool {
	if a.snapshot.EpicAuth.State == "ready" || a.snapshot.EpicAuth.State == "refresh" {
		return false
	}
	for _, request := range a.imports {
		game := request.Game
		if !a.importedGame(game.ID) {
			return true
		}
	}
	return false
}

func (a *app) fillImportedArtwork(worker *service.Service, ids []string, key string) {
	if len(ids) == 0 || a.win == nil {
		return
	}
	if len(a.importArtTasks) == 0 {
		a.importArtDone, a.importArtTotal = 0, 0
	}
	if a.importArtTasks == nil {
		a.importArtTasks = map[string]*importArtworkTask{}
	}
	tasks := make([]*importArtworkTask, len(ids))
	for i, id := range ids {
		a.cancelImportedArtwork(id)
		ctx, cancel := context.WithCancel(context.Background())
		tasks[i] = &importArtworkTask{ctx: ctx, cancel: cancel}
		a.importArtTasks[id] = tasks[i]
		a.importArtTotal++
		if a.page == "Steam 快捷方式" && a.shortcutTab == 1 && a.shortcutManagedID(a.shortcutID) == id {
			cancel()
		}
	}
	go func() {
		for i, id := range ids {
			task := tasks[i]
			ctx := task.ctx
			items, err := worker.FillArtworkWith(ctx, id, key, func(id string, kind model.ArtworkKind, data []byte, onlyMissing bool) error {
				a.serviceMu.Lock()
				defer a.serviceMu.Unlock()
				if err := ctx.Err(); err != nil {
					return err
				}
				entry, ok := a.svc.State.Accounts[a.svc.Profile.AccountID][id]
				if a.svc.Profile.AccountID != worker.Profile.AccountID || a.svc.Profile.Root != worker.Profile.Root || !ok || entry.AppID != worker.State.Accounts[worker.Profile.AccountID][id].AppID {
					return fmt.Errorf("快捷方式关联已变化，已停止自动补图")
				}
				return a.svc.ApplyArtwork(id, kind, data, onlyMissing)
			})
			if err != nil {
				items = append(items, model.Result{Name: worker.State.Accounts[worker.Profile.AccountID][id].Game.Name + " / 封面", Message: err.Error(), Failed: true})
			}
			a.win.Update(func() {
				a.importArtDone++
				if a.importArtTasks[id] == task {
					delete(a.importArtTasks, id)
				}
				if ctx.Err() == nil {
					a.results = append(a.results, items...)
					a.loadCurrent()
				}
				task.cancel()
			})
		}
	}()
}
