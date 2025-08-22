package models

import (
	"context"
	"github.com/mark3labs/mcp-go/mcp"
)

type Tool struct {
	Definition mcp.Tool
	Handler    func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// BlobServiceWritableSettings represents the BlobServiceWritableSettings schema from the OpenAPI specification
type BlobServiceWritableSettings struct {
	Frontendmemorythrottlingenabled bool `json:"frontEndMemoryThrottlingEnabled,omitempty"` // Switch of front end memory throttling.
	Frontendminthreadpoolthreads int `json:"frontEndMinThreadPoolThreads,omitempty"` // Front end minimum number of threads in thread pool.
	Frontendthreadpoolbasedkeepalivemonitorintervalinseconds int `json:"frontEndThreadPoolBasedKeepAliveMonitorIntervalInSeconds,omitempty"` // Monitor interval (in seconds) of front end thread pool based keep-alive monitor.
	Frontendthreadpoolbasedkeepalivepercentage float32 `json:"frontEndThreadPoolBasedKeepAlivePercentage,omitempty"` // Percentage (%) of front end thread pool based keep-alive.
	Frontendcpubasedkeepalivethrottlingenabled bool `json:"frontEndCpuBasedKeepAliveThrottlingEnabled,omitempty"` // Switch of front end CPU based keep-alive throttling.
	Frontendcpubasedkeepalivethrottlingpercentrequeststothrottle float32 `json:"frontEndCpuBasedKeepAliveThrottlingPercentRequestsToThrottle,omitempty"` // Threshold (% percentage) of requests to throttle in front end CPU based keep-alive throttling.
	Frontendmaxmillisecondsbetweenmemorysamples int `json:"frontEndMaxMillisecondsBetweenMemorySamples,omitempty"` // Maximum interval (in millisecond) between memory samples of front end.
	Frontendmemorythrottlethresholdsettings string `json:"frontEndMemoryThrottleThresholdSettings,omitempty"` // Front end memory throttle threshold settings.
	Frontendcpubasedkeepalivethrottlingcpumonitorintervalinseconds int `json:"frontEndCpuBasedKeepAliveThrottlingCpuMonitorIntervalInSeconds,omitempty"` // Interval (in second) of CPU monitor for front end CPU based keep-alive throttling.
	Frontendcpubasedkeepalivethrottlingpercentcputhreshold float32 `json:"frontEndCpuBasedKeepAliveThrottlingPercentCpuThreshold,omitempty"` // Threshold (% percentage) of front end CPU based keep-alive throttling.
	Frontendthreadpoolbasedkeepaliveiocompletionthreshold int `json:"frontEndThreadPoolBasedKeepAliveIOCompletionThreshold,omitempty"` // Threshold of front end thread pool based keep-alive IO completion.
	Frontendthreadpoolbasedkeepaliveworkerthreadthreshold int `json:"frontEndThreadPoolBasedKeepAliveWorkerThreadThreshold,omitempty"` // Threshold of front end thread pool based keep-alive worker thread.
	Frontenduseslatimeinavailability bool `json:"frontEndUseSlaTimeInAvailability,omitempty"` // Switch of whether front end uses SLA time in availability.
	Frontendcallbackthreadscount int `json:"frontEndCallbackThreadsCount,omitempty"` // Front end callback threads count.
	Frontendhttplistenport int `json:"frontEndHttpListenPort,omitempty"` // The HTTP port of the storage service front end.
	Frontendhttpslistenport int `json:"frontEndHttpsListenPort,omitempty"` // The HTTPs port of the storage service front end.
}

// BlobService represents the BlobService schema from the OpenAPI specification
type BlobService struct {
	Id string `json:"id,omitempty"` // Resource ID.
	Location string `json:"location,omitempty"` // Resource location.
	Name string `json:"name,omitempty"` // Resource Name.
	Tags map[string]interface{} `json:"tags,omitempty"` // Resource tags.
	TypeField string `json:"type,omitempty"` // Resource type.
}

// BlobServiceProperties represents the BlobServiceProperties schema from the OpenAPI specification
type BlobServiceProperties struct {
	Healthstatus string `json:"healthStatus,omitempty"` // Current health status.
	Version string `json:"version,omitempty"` // Storage service version.
}

// BlobServiceSettings represents the BlobServiceSettings schema from the OpenAPI specification
type BlobServiceSettings struct {
	Frontendmaxmillisecondsbetweenmemorysamples int `json:"frontEndMaxMillisecondsBetweenMemorySamples,omitempty"` // Maximum interval (in millisecond) between memory samples of front end.
	Frontendmemorythrottlethresholdsettings string `json:"frontEndMemoryThrottleThresholdSettings,omitempty"` // Front end memory throttle threshold settings.
	Frontendcpubasedkeepalivethrottlingcpumonitorintervalinseconds int `json:"frontEndCpuBasedKeepAliveThrottlingCpuMonitorIntervalInSeconds,omitempty"` // Interval (in second) of CPU monitor for front end CPU based keep-alive throttling.
	Frontendcpubasedkeepalivethrottlingpercentcputhreshold float32 `json:"frontEndCpuBasedKeepAliveThrottlingPercentCpuThreshold,omitempty"` // Threshold (% percentage) of front end CPU based keep-alive throttling.
	Frontendthreadpoolbasedkeepaliveiocompletionthreshold int `json:"frontEndThreadPoolBasedKeepAliveIOCompletionThreshold,omitempty"` // Threshold of front end thread pool based keep-alive IO completion.
	Frontendthreadpoolbasedkeepaliveworkerthreadthreshold int `json:"frontEndThreadPoolBasedKeepAliveWorkerThreadThreshold,omitempty"` // Threshold of front end thread pool based keep-alive worker thread.
	Frontenduseslatimeinavailability bool `json:"frontEndUseSlaTimeInAvailability,omitempty"` // Switch of whether front end uses SLA time in availability.
	Frontendcallbackthreadscount int `json:"frontEndCallbackThreadsCount,omitempty"` // Front end callback threads count.
	Frontendmemorythrottlingenabled bool `json:"frontEndMemoryThrottlingEnabled,omitempty"` // Switch of front end memory throttling.
	Frontendminthreadpoolthreads int `json:"frontEndMinThreadPoolThreads,omitempty"` // Front end minimum number of threads in thread pool.
	Frontendthreadpoolbasedkeepalivemonitorintervalinseconds int `json:"frontEndThreadPoolBasedKeepAliveMonitorIntervalInSeconds,omitempty"` // Monitor interval (in seconds) of front end thread pool based keep-alive monitor.
	Frontendthreadpoolbasedkeepalivepercentage float32 `json:"frontEndThreadPoolBasedKeepAlivePercentage,omitempty"` // Percentage (%) of front end thread pool based keep-alive.
	Frontendcpubasedkeepalivethrottlingenabled bool `json:"frontEndCpuBasedKeepAliveThrottlingEnabled,omitempty"` // Switch of front end CPU based keep-alive throttling.
	Frontendcpubasedkeepalivethrottlingpercentrequeststothrottle float32 `json:"frontEndCpuBasedKeepAliveThrottlingPercentRequestsToThrottle,omitempty"` // Threshold (% percentage) of requests to throttle in front end CPU based keep-alive throttling.
	Frontendhttplistenport int `json:"frontEndHttpListenPort,omitempty"` // The HTTP port of the storage service front end.
	Frontendhttpslistenport int `json:"frontEndHttpsListenPort,omitempty"` // The HTTPs port of the storage service front end.
	Blobsvccontainergcinterval int `json:"blobSvcContainerGcInterval,omitempty"` // The interval, in seconds, of container garbage collection.
	Blobsvcshallowgcinterval int `json:"blobSvcShallowGcInterval,omitempty"` // The interval ,in seconds, of shallow garbage collection.
	Blobsvcstreammapmincontaineroccupancypercent int `json:"blobSvcStreamMapMinContainerOccupancyPercent,omitempty"` // The minimal container occupancy percent for stream mapping.
}
