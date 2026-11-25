package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

type blockedActionError struct {
	reason string
}

func (e *blockedActionError) Error() string {
	return e.reason
}

func (a *app) runWorker(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		run, err := a.store.claimNextRun()
		if err != nil {
			log.Printf("claim maintenance run: %v", err)
		} else if run != nil {
			a.processMaintenanceRun(ctx, run)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *app) processMaintenanceRun(parent context.Context, source *queuedSource) {
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()

	pages, err := a.store.searchPages(string(source.Content), 8)
	if err != nil {
		a.failRun(source.RunID, fmt.Errorf("load wiki pages: %w", err))
		return
	}
	instructions := ""
	if source.FollowUpID != "" {
		var followUpPages []wikiPage
		instructions, followUpPages, err = a.store.followUpInvestigationContext(source.FollowUpID)
		if err != nil {
			a.failRun(source.RunID, err)
			return
		}
		seenPages := make(map[string]bool, len(pages)+len(followUpPages))
		for _, page := range pages {
			seenPages[page.Slug] = true
		}
		for _, page := range followUpPages {
			if !seenPages[page.Slug] {
				pages = append(pages, page)
				seenPages[page.Slug] = true
			}
		}
	}
	sourceRef := "source-version:" + source.SourceVersion
	plan, err := a.llm.buildMaintenancePlan(ctx, source.SourceTitle, source.Content, sourceRef, instructions, pages)
	if err != nil {
		a.failRun(source.RunID, err)
		return
	}
	if err := a.store.validatePlanActionScopes(plan.Actions); err != nil {
		a.failRun(source.RunID, fmt.Errorf("validate action impact scope: %w", err))
		return
	}
	if err := a.store.saveRunPlan(source.RunID, source.SourceVersion, plan); err != nil {
		a.failRun(source.RunID, fmt.Errorf("save validated maintenance plan: %w", err))
		return
	}

	completed := make(map[string]bool, len(plan.Actions))
	systemFollowups := make([]followUpOutput, 0)
	runErrors := make([]string, 0)
	partial := false
	for _, action := range plan.Actions {
		blockReason := ""
		for _, dependency := range action.DependsOn {
			if !completed[dependency] {
				blockReason = "A prerequisite action did not complete successfully."
				break
			}
		}
		if blockReason != "" {
			if err := a.store.updateAction(source.RunID, action.ID, "blocked", blockReason, nil); err != nil {
				log.Printf("block action %s: %v", action.ID, err)
				runErrors = append(runErrors, err.Error())
			}
			partial = true
			runErrors = append(runErrors, fmt.Sprintf("Action %s blocked: %s", action.ID, blockReason))
			systemFollowups = append(systemFollowups, actionFollowUp(action, sourceRef, blockReason))
			continue
		}

		result, err := a.executeMaintenanceAction(source.RunID, sourceRef, action)
		if err == nil {
			completed[action.ID] = true
			if result == "skipped" {
				if err := a.store.updateAction(source.RunID, action.ID, "skipped", "Target state was already satisfied.", nil); err != nil {
					log.Printf("record skipped action %s: %v", action.ID, err)
					partial = true
					runErrors = append(runErrors, err.Error())
				}
			}
			continue
		}

		partial = true
		var blocked *blockedActionError
		status := "failed"
		if errors.As(err, &blocked) {
			status = "blocked"
		}
		if updateErr := a.store.updateAction(source.RunID, action.ID, status, err.Error(), nil); updateErr != nil {
			log.Printf("record %s action %s: %v", status, action.ID, updateErr)
			runErrors = append(runErrors, updateErr.Error())
		}
		log.Printf("maintenance run %s action %s %s: %v", source.RunID, action.ID, status, err)
		runErrors = append(runErrors, fmt.Sprintf("Action %s %s: %v", action.ID, status, err))
		if status == "blocked" {
			systemFollowups = append(systemFollowups, actionFollowUp(action, sourceRef, err.Error()))
		}
	}

	followups := append(plan.Analysis.FollowUpCandidates, systemFollowups...)
	if err := a.store.createFollowUps(source.RunID, followups); err != nil {
		log.Printf("persist follow-ups for run %s: %v", source.RunID, err)
		partial = true
		runErrors = append(runErrors, err.Error())
	}
	status := "completed"
	if partial {
		status = "partial"
	}
	if err := a.store.setRunState(source.RunID, status, plan.Analysis.Summary, strings.Join(runErrors, "; ")); err != nil {
		log.Printf("finish maintenance run %s: %v", source.RunID, err)
	}
}

func (a *app) executeMaintenanceAction(runID, sourceRef string, action maintenanceAction) (string, error) {
	input, err := decodeActionInput(action.Type, action.Input)
	if err != nil {
		return "", err
	}
	switch action.Type {
	case "create_page":
		result, err := a.store.commitPageRevision(runID, action.ID, input.Path, input.Content, "", input.SourceRefs, true)
		if err != nil {
			return "", err
		}
		if result.Skipped {
			return "skipped", nil
		}
		return "succeeded", nil
	case "update_page":
		page, err := a.store.getCurrentPageByRef(input.PageRef)
		if err != nil {
			return "", &blockedActionError{reason: "Target page is no longer available."}
		}
		result, err := a.store.commitPageRevision(runID, action.ID, page.Slug, input.Content,
			strings.TrimPrefix(input.BaseRevisionRef, "revision:"), input.SourceRefs, false)
		if err != nil {
			return "", err
		}
		if result.Skipped {
			return "skipped", nil
		}
		return "succeeded", nil
	case "archive_page":
		if err := a.store.archivePage(runID, action.ID, input.PageRef, strings.TrimPrefix(input.BaseRevisionRef, "revision:")); err != nil {
			return "", err
		}
		return "succeeded", nil
	case "rename_page":
		if err := a.store.renamePage(runID, action.ID, input.PageRef, strings.TrimPrefix(input.BaseRevisionRef, "revision:"), input.NewPath); err != nil {
			return "", err
		}
		return "succeeded", nil
	case "merge_pages":
		if err := a.store.mergePages(runID, action.ID, input.SourcePageRef, strings.TrimPrefix(input.SourceBaseRevisionRef, "revision:"),
			input.TargetPageRef, strings.TrimPrefix(input.TargetBaseRevisionRef, "revision:"), input.Content, input.SourceRefs); err != nil {
			return "", err
		}
		return "succeeded", nil
	default:
		return "", fmt.Errorf("unsupported maintenance action %q", action.Type)
	}
}

func actionFollowUp(action maintenanceAction, sourceRef, reason string) followUpOutput {
	input, _ := decodeActionInput(action.Type, action.Input)
	pageRefs := []string{}
	sourceRefs := []string{sourceRef}
	switch action.Type {
	case "create_page":
		pageRefs = append(pageRefs, "path:"+input.Path)
	case "update_page", "rename_page", "archive_page":
		pageRefs = append(pageRefs, input.PageRef)
	case "merge_pages":
		pageRefs = append(pageRefs, input.SourcePageRef, input.TargetPageRef)
	}
	return followUpOutput{
		Type:       "user_decision",
		Question:   "Review the blocked wiki maintenance action.",
		Reason:     strings.TrimSpace(reason),
		SourceRefs: sourceRefs,
		PageRefs:   pageRefs,
	}
}

func (a *app) failRun(runID string, err error) {
	if updateErr := a.store.setRunState(runID, "failed", "", err.Error()); updateErr != nil {
		log.Printf("mark run %s failed: %v (original error: %v)", runID, updateErr, err)
		return
	}
	log.Printf("maintenance run %s failed: %v", runID, err)
}
