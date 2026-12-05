package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type dependencyContext struct {
	ID       string     `json:"id"`
	Status   TaskStatus `json:"status"`
	Evidence string     `json:"evidence,omitempty"`
}

type taskContext struct {
	Spec         string              `json:"spec"`
	SpecHash     string              `json:"spec_sha256"`
	Task         Task                `json:"task"`
	Dependencies []dependencyContext `json:"dependencies"`
}

func selectedTaskContext(project, name, id string) (taskContext, error) {
	run, err := location(project, name)
	if err != nil {
		return taskContext{}, err
	}
	var state State
	if err := readJSON(filepath.Join(run, "state.json"), &state); err != nil {
		return taskContext{}, err
	}
	if err := validateState(state); err != nil {
		return taskContext{}, err
	}
	digest, err := specHash(run)
	if err != nil || !equals(state.Approval, digest) || state.Blocked {
		return taskContext{}, errors.New("run blocked or spec not current and approved")
	}
	for _, task := range state.Tasks {
		if task.ID != id {
			continue
		}
		task.Evidence = boundedText(task.Evidence, 256)
		result := taskContext{Spec: filepath.Join(run, "spec.md"), SpecHash: digest, Task: task, Dependencies: []dependencyContext{}}
		for _, dependency := range task.Depends {
			for _, source := range state.Tasks {
				if source.ID == dependency {
					result.Dependencies = append(result.Dependencies, dependencyContext{source.ID, source.Status, boundedText(source.Evidence, 256)})
				}
			}
		}
		data, err := json.Marshal(result)
		if err != nil {
			return taskContext{}, err
		}
		if len(data) > 8192 {
			return taskContext{}, errors.New("task context exceeds 8192 bytes; split task or read approved plan directly")
		}
		return result, nil
	}
	return taskContext{}, errors.New("unknown task")
}

func contextCommand(args []string) error {
	if len(args) != 3 {
		return errors.New("usage: engineering context PROJECT RUN TASK")
	}
	result, err := selectedTaskContext(args[0], args[1], args[2])
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(result)
}
