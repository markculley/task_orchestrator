package models

type Task struct {
	BinPath         string   `json:"bin_path"`
	ProcName        string   `json:"proc_name"`
	Args            []string `json:"args,omitempty"`
	DeadlineSeconds int      `json:"deadline_seconds,omitempty"`
	Priority        int      `json:"priority,omitempty"`
}

type ConfigTasks struct {
	Version string `json:"version,omitempty"`
	Tasks   []Task `json:"tasks"`
}
