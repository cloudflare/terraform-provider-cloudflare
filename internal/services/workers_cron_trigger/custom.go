// This file is intentionally NOT code-generated.

package workers_cron_trigger

import (
	"sort"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The schedules API returns a script's schedules in no set order: the query
// that lists them has no ORDER BY, and a PUT keeps the rows of crons that
// didn't change and inserts the others. It also trims spaces from each cron.
// schedules is an ordered list and each schedule is keyed by its cron, so the
// functions below match the response to the prior state or plan by cron, with
// spaces trimmed.

// unmarshalKeepingScheduleOrder is apijson.Unmarshal followed by
// reorderSchedulesByCron, for Read and ImportState. A cron that matches one in
// the prior state keeps the prior spelling, so a configured cron with spaces
// around it doesn't plan a change after every refresh.
func unmarshalKeepingScheduleOrder(data []byte, env *WorkersCronTriggerResultEnvelope) error {
	var prior []string
	var spelling map[string]types.String
	if env.Result != nil && env.Result.Schedules != nil {
		prior = scheduleCrons(env.Result.Schedules)
		spelling = make(map[string]types.String, len(*env.Result.Schedules))
		for _, schedule := range *env.Result.Schedules {
			if cron, ok := scheduleCron(schedule); ok {
				spelling[cron] = schedule.Cron
			}
		}
	}
	if err := apijson.Unmarshal(data, env); err != nil {
		return err
	}
	if env.Result == nil || env.Result.Schedules == nil {
		return nil
	}
	reorderSchedulesByCron(env.Result.Schedules, prior)
	for _, schedule := range *env.Result.Schedules {
		if cron, ok := scheduleCron(schedule); ok {
			if raw, ok := spelling[cron]; ok {
				schedule.Cron = raw
			}
		}
	}
	return nil
}

// unmarshalComputedSchedules is apijson.UnmarshalComputed, for Create and
// Update. UnmarshalComputed fills each planned schedule's created_on and
// modified_on from the response schedule at the same index, so they are then
// set again from the response schedule with the same cron.
func unmarshalComputedSchedules(data []byte, env *WorkersCronTriggerResultEnvelope) error {
	if err := apijson.UnmarshalComputed(data, env); err != nil {
		return err
	}
	if env.Result == nil || env.Result.Schedules == nil {
		return nil
	}
	var response WorkersCronTriggerResultEnvelope
	if err := apijson.Unmarshal(data, &response); err != nil {
		return err
	}
	if response.Result == nil || response.Result.Schedules == nil {
		return nil
	}
	byCron := make(map[string]*WorkersCronTriggerSchedulesModel, len(*response.Result.Schedules))
	for _, schedule := range *response.Result.Schedules {
		if cron, ok := scheduleCron(schedule); ok {
			byCron[cron] = schedule
		}
	}
	for _, schedule := range *env.Result.Schedules {
		cron, ok := scheduleCron(schedule)
		if !ok {
			continue
		}
		if returned, ok := byCron[cron]; ok {
			schedule.CreatedOn = returned.CreatedOn
			schedule.ModifiedOn = returned.ModifiedOn
		}
	}
	return nil
}

func scheduleCrons(schedules *[]*WorkersCronTriggerSchedulesModel) []string {
	if schedules == nil {
		return nil
	}
	crons := make([]string, 0, len(*schedules))
	for _, schedule := range *schedules {
		if cron, ok := scheduleCron(schedule); ok {
			crons = append(crons, cron)
		}
	}
	return crons
}

func scheduleCron(schedule *WorkersCronTriggerSchedulesModel) (string, bool) {
	if schedule == nil || schedule.Cron.IsNull() || schedule.Cron.IsUnknown() {
		return "", false
	}
	return strings.TrimSpace(schedule.Cron.ValueString()), true
}

// reorderSchedulesByCron sorts schedules into the order of prior, matching by
// cron. Schedules whose cron isn't in prior go after the rest, in the order the
// API returned them.
func reorderSchedulesByCron(schedules *[]*WorkersCronTriggerSchedulesModel, prior []string) {
	if schedules == nil || len(prior) == 0 {
		return
	}
	position := make(map[string]int, len(prior))
	for i, cron := range prior {
		if _, ok := position[cron]; !ok {
			position[cron] = i
		}
	}
	rank := func(schedule *WorkersCronTriggerSchedulesModel) int {
		if cron, ok := scheduleCron(schedule); ok {
			if i, ok := position[cron]; ok {
				return i
			}
		}
		return len(prior)
	}
	sort.SliceStable(*schedules, func(i, j int) bool {
		return rank((*schedules)[i]) < rank((*schedules)[j])
	})
}
