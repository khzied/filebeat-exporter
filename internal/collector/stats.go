package collector

import "encoding/json"

// beatInfo is the reply of Filebeat's "/" endpoint.
type beatInfo struct {
	Beat    string `json:"beat"`
	Version string `json:"version"`
}

// stats is the part of Filebeat's "/stats" reply that is exported. Beat and
// LibBeat are pointers so that a reply without them can be rejected; number
// fields are pointers where some supported Filebeat versions lack them.
type stats struct {
	Beat      *beatStats     `json:"beat"`
	LibBeat   *libbeatStats  `json:"libbeat"`
	Filebeat  filebeatStats  `json:"filebeat"`
	Registrar registrarStats `json:"registrar"`
	System    systemStats    `json:"system"`
}

type beatStats struct {
	CPU struct {
		System cpuStats `json:"system"`
		User   cpuStats `json:"user"`
	} `json:"cpu"`
	Info struct {
		Uptime millis `json:"uptime"`
	} `json:"info"`
	Memstats struct {
		GCNext      float64 `json:"gc_next"`
		MemoryAlloc float64 `json:"memory_alloc"`
		MemoryTotal float64 `json:"memory_total"`
		RSS         float64 `json:"rss"`
	} `json:"memstats"`
	Runtime struct {
		Goroutines float64 `json:"goroutines"`
	} `json:"runtime"`
}

type cpuStats struct {
	Ticks float64 `json:"ticks"`
	Time  millis  `json:"time"`
}

// millis decodes {"ms": 123}, or the bare 123 sent by old Filebeat releases.
type millis float64

func (m *millis) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] != '{' {
		return json.Unmarshal(b, (*float64)(m))
	}
	var v struct {
		MS float64 `json:"ms"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*m = millis(v.MS)
	return nil
}

func (m millis) seconds() float64 { return float64(m) / 1000 }

type filebeatStats struct {
	Events struct {
		Active *float64 `json:"active"`
		Added  *float64 `json:"added"`
		Done   *float64 `json:"done"`
	} `json:"events"`
	Harvester struct {
		Closed    float64 `json:"closed"`
		OpenFiles float64 `json:"open_files"`
		Running   float64 `json:"running"`
		Skipped   float64 `json:"skipped"`
		Started   float64 `json:"started"`
	} `json:"harvester"`
	Input struct {
		Log struct {
			Files struct {
				Renamed   float64 `json:"renamed"`
				Truncated float64 `json:"truncated"`
			} `json:"files"`
		} `json:"log"`
	} `json:"input"`
}

type libbeatStats struct {
	Config struct {
		Module struct {
			Running float64 `json:"running"`
			Starts  float64 `json:"starts"`
			Stops   float64 `json:"stops"`
		} `json:"module"`
		Reloads float64 `json:"reloads"`
	} `json:"config"`
	Output struct {
		Events struct {
			Acked      float64 `json:"acked"`
			Active     float64 `json:"active"`
			Batches    float64 `json:"batches"`
			Dropped    float64 `json:"dropped"`
			Duplicates float64 `json:"duplicates"`
			Failed     float64 `json:"failed"`

			TooMany    *float64 `json:"toomany"`
			DeadLetter *float64 `json:"dead_letter"`
		} `json:"events"`
		Read  ioStats `json:"read"`
		Write ioStats `json:"write"`
		Type  string  `json:"type"`
	} `json:"output"`
	Pipeline struct {
		Clients float64 `json:"clients"`
		Events  struct {
			Active    float64 `json:"active"`
			Dropped   float64 `json:"dropped"`
			Failed    float64 `json:"failed"`
			Filtered  float64 `json:"filtered"`
			Published float64 `json:"published"`
			Retry     float64 `json:"retry"`
		} `json:"events"`
		Queue struct {
			Acked     float64  `json:"acked"`
			MaxEvents *float64 `json:"max_events"`
			Filled    struct {
				Pct *float64 `json:"pct"`
			} `json:"filled"`
		} `json:"queue"`
	} `json:"pipeline"`
}

type ioStats struct {
	Bytes  float64 `json:"bytes"`
	Errors float64 `json:"errors"`
}

type registrarStats struct {
	States struct {
		Cleanup float64 `json:"cleanup"`
		Current float64 `json:"current"`
		Update  float64 `json:"update"`
	} `json:"states"`
	Writes struct {
		Fail    float64 `json:"fail"`
		Success float64 `json:"success"`
		Total   float64 `json:"total"`
	} `json:"writes"`
}

type systemStats struct {
	CPU struct {
		Cores float64 `json:"cores"`
	} `json:"cpu"`
	Load struct {
		loadStats
		Norm loadStats `json:"norm"`
	} `json:"load"`
}

type loadStats struct {
	M1  float64 `json:"1"`
	M5  float64 `json:"5"`
	M15 float64 `json:"15"`
}
