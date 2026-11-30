package view

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	utilsMocks "github.com/jsdelivr/globalping-cli/mocks/utils"
	"github.com/jsdelivr/globalping-cli/utils"
	"github.com/jsdelivr/globalping-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func newPingTestRun(ctx *Context, clock utils.Utils) *InfinitePingRun {
	var now func() time.Time

	if clock != nil {
		now = clock.Now
	}

	run := NewInfinitePingRun(ctx.Protocol, ctx.Packets, defaultCurrentTime, now)
	run.Add(measurementID1, defaultCurrentTime)

	return run
}

func outputPing(viewer Viewer, run *InfinitePingRun, ctx *Context, m *globalping.Measurement) (string, error) {
	streamRawOutput := len(m.Results) == 1 && !ctx.Table && !ctx.ToLatency
	output, err := run.Update(m, streamRawOutput, ctx.MeasurementsCreated)

	if err != nil {
		return "", err
	}

	return viewer.OutputInfinite(output)
}

func Test_OutputInfinite_SingleProbe_InProgress(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(500 * time.Millisecond)).Times(3)

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	errW := new(bytes.Buffer)
	printer := NewPrinter(nil, w, errW)
	printer.DisableStyling()
	run := newPingTestRun(ctx, utilsMock)
	viewer := NewViewer(ctx, printer)

	measurement := createPingMeasurement(measurementID1)
	measurement.Status = globalping.MeasurementStatusInProgress
	measurement.Results[0].Result.Status = globalping.TestStatusInProgress
	measurement.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.`

	_, err := outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assert.Equal(t, apiCreditInfo+
		"> Berlin, DE, EU, Deutsche Telekom AG (AS3320)\n", errW.String())
	assert.Equal(t, `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
`,
		w.String(),
	)

	measurement.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms`

	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assert.Equal(t, apiCreditInfo+
		"> Berlin, DE, EU, Deutsche Telekom AG (AS3320)\n", errW.String())
	assert.Equal(t, `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
`,
		w.String(),
	)

	measurement.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=56 time=12.7 ms`

	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assert.Equal(t, apiCreditInfo+
		"> Berlin, DE, EU, Deutsche Telekom AG (AS3320)\n", errW.String())
	assert.Equal(t, `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=56 time=12.7 ms
`,
		w.String(),
	)

	expectedStats := &MeasurementStats{Sent: 2, Rcv: 2, Lost: 0, Loss: 0, Last: 12.7, Min: 12.7,
		Avg: 12.8, Max: 12.9, Time: 500, Tsum: 25.6, Tsum2: 327.7, Mdev: 0.0999}
	assertMeasurementStats(t, expectedStats, run.rounds[0].stats[0])

	measurement.Status = globalping.MeasurementStatusFinished
	measurement.Results[0].Result.Status = globalping.TestStatusFinished
	measurement.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=56 time=12.7 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=56 time=13.0 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 1001ms
rtt min/avg/max/mdev = 12.711/12.854/12.952/0.103 ms`

	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assert.Equal(t, apiCreditInfo+
		"> Berlin, DE, EU, Deutsche Telekom AG (AS3320)\n", errW.String())
	assert.Equal(t, `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=56 time=12.7 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=56 time=13.0 ms
`,
		w.String(),
	)

	expectedStats = &MeasurementStats{Sent: 3, Rcv: 3, Lost: 0, Loss: 0, Last: 13, Min: 12.7,
		Avg: 12.8666, Max: 13, Time: 1001, Tsum: 38.6, Tsum2: 496.7, Mdev: 0.1247}
	assertMeasurementStats(t, expectedStats, run.completed[0])

	ctx.MeasurementsCreated = 2
	run.Add(measurementID2, defaultCurrentTime.Add(1*time.Millisecond))
	measurement.ID = measurementID2
	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assert.Equal(t, apiCreditInfo+
		"> Berlin, DE, EU, Deutsche Telekom AG (AS3320)\n", errW.String())
	assert.Equal(t,
		`PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=56 time=12.7 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=56 time=13.0 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=4 ttl=56 time=12.9 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=5 ttl=56 time=12.7 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=6 ttl=56 time=13.0 ms
`,
		w.String(),
	)

	expectedStats = &MeasurementStats{Sent: 6, Rcv: 6, Lost: 0, Loss: 0, Last: 13, Min: 12.7,
		Avg: 12.8666, Max: 13, Time: 2002, Tsum: 77.2, Tsum2: 993.4, Mdev: 0.1247}
	assertMeasurementStats(t, expectedStats, run.completed[0])
}

func Test_OutputInfinite_SingleProbe_Failed(t *testing.T) {
	measurement := createPingMeasurement(measurementID1)
	measurement.Status = globalping.MeasurementStatusFinished
	measurement.Results[0].Result.Status = globalping.TestStatusFailed
	measurement.Results[0].Result.FailureSource = globalping.FailureSourceResolver
	measurement.Results[0].Result.RawOutput = `ping: cdn.jsdelivr.net.xc: Name or service not known`

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)
	_, err := outputPing(viewer, run, ctx, measurement)
	assert.Equal(t, "all probes failed", err.Error())

	assert.Equal(t,
		`> Berlin, DE, EU, Deutsche Telekom AG (AS3320) — Resolver error
ping: cdn.jsdelivr.net.xc: Name or service not known
`,
		w.String(),
	)

	assert.Nil(t, run.completed)
}

func Test_OutputInfinite_SingleProbe_TableUsesTableOutput(t *testing.T) {
	measurement := createPingMeasurement(measurementID1)
	measurement.Results[0].Result.StatsRaw = json.RawMessage(`{"min":null,"avg":null,"max":null,"total":3,"rcv":0,"drop":3,"loss":100,"mdev":0}`)
	measurement.Results[0].Result.TimingsRaw = json.RawMessage(`[]`)
	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	ctx.Table = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)

	output, err := outputPing(viewer, run, ctx, measurement)

	assert.NoError(t, err)
	assert.Contains(t, w.String(), "Location")
	assert.Contains(t, w.String(), "Sent")
	assert.NotContains(t, w.String(), "PING ")
	assert.NotContains(t, w.String(), tableTimeoutValue)

	viewer.OutputPingSummary(output, run.Summary())

	assert.Contains(t, w.String(), tableTimeoutValue)
	assert.Equal(t, 1, ctx.TableOutputRows)
}

func Test_DecodePingMeasurementStats_PreservesNullableCells(t *testing.T) {
	result := &globalping.ProbeResult{
		StatsRaw:   json.RawMessage(`{"min":null,"avg":null,"max":null,"total":1,"rcv":1,"drop":0,"loss":0,"mdev":0}`),
		TimingsRaw: json.RawMessage(`[{"rtt":1.234}]`),
	}

	stats := decodePingMeasurementStats(result)
	require.NotNil(t, stats)
	merged := mergeMeasurementStats(*NewMeasurementStats(), stats)

	assert.Equal(t, [7]string{"", "1", "0.00%", "1.23 ms", "-", "-", "-"}, pingTableRowValues(merged, true))
}

func Test_DecodePingMeasurementStats_PreservesZeroValues(t *testing.T) {
	result := &globalping.ProbeResult{
		StatsRaw:   json.RawMessage(`{"min":0,"avg":0,"max":0,"total":1,"rcv":1,"drop":0,"loss":0,"mdev":0}`),
		TimingsRaw: json.RawMessage(`[{"rtt":0}]`),
	}

	stats := decodePingMeasurementStats(result)
	require.NotNil(t, stats)
	merged := mergeMeasurementStats(*NewMeasurementStats(), stats)

	assert.Equal(t, [7]string{"", "1", "0.00%", "0.00 ms", "0.00 ms", "0.00 ms", "0.00 ms"}, pingTableRowValues(merged, true))
}

func Test_OutputInfinite_SingleProbe_LatencyUsesCompletedOutput(t *testing.T) {
	measurement := createPingMeasurement(measurementID1)
	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	ctx.ToLatency = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)

	output, err := outputPing(viewer, run, ctx, measurement)

	require.NoError(t, err)
	assert.Contains(t, output, "Location")
	assert.Contains(t, output, "|    1 |   0.00% |  17.6 ms")
	assert.Equal(t, output, w.String())
	assert.False(t, ctx.Table)
	assert.Equal(t, 1, ctx.TableOutputRows)
}

func Test_OutputInfinite_Table_AllFailedWithoutStats(t *testing.T) {
	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	ctx.Table = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)
	_, err := outputPing(viewer, run, ctx, createPingMeasurement(measurementID1))
	require.NoError(t, err)
	w.Reset()

	measurement := createPingMeasurement(measurementID2)
	measurement.Results[0].Result.Status = globalping.TestStatusFailed
	measurement.Results[0].Result.RawOutput = "ping: unknown host"
	measurement.Results[0].Result.StatsRaw = nil
	measurement.Results[0].Result.TimingsRaw = nil
	run.Add(measurementID2, defaultCurrentTime)

	output, err := outputPing(viewer, run, ctx, measurement)
	failureOutput := w.String()
	viewer.OutputPingSummary(output, run.Summary())

	assert.EqualError(t, err, "all probes failed")
	assert.Equal(t, failureOutput, w.String())
	assert.Equal(t, "\033[2A\033[0J"+`> Berlin, DE, EU, Deutsche Telekom AG (AS3320) — Error
ping: unknown host
`, failureOutput)
	assert.Equal(t, 0, ctx.TableOutputRows)
}

func Test_OutputInfinite_Table_AllFailedWithPacketStatsTerminates(t *testing.T) {
	measurement := createPingMeasurement(measurementID1)
	measurement.Results[0].Result.Status = globalping.TestStatusFailed
	measurement.Results[0].Result.RawOutput = "The measurement command timed out."

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	ctx.Table = true
	ctx.CIMode = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)

	output, err := outputPing(viewer, run, ctx, measurement)

	assert.ErrorIs(t, err, ErrAllProbesFailed)
	assert.Empty(t, output)
	assert.Contains(t, w.String(), " — Error\n"+measurement.Results[0].Result.RawOutput)
	assert.NotContains(t, w.String(), "Location")
	assert.Equal(t, 0, ctx.TableOutputRows)
	assert.Nil(t, run.completed)
}

func Test_OutputInfinite_FailedOrOfflineRoundCountsOnlyTargetFailures(t *testing.T) {
	partialStats := json.RawMessage(`{"min":null,"avg":null,"max":null,"total":0,"rcv":0,"drop":0,"loss":0}`)
	partialTimings := json.RawMessage(`[{"rtt":5},{"rtt":7}]`)

	type expectation struct {
		sent        int
		rcv         int
		lost        int
		avg         float64
		tsum2       float64
		restoredRow string
	}

	counted := expectation{sent: 17, rcv: 3, lost: 14, avg: (5.457 + 5 + 7) / 3, tsum2: 29.778849 + 25 + 49, restoredRow: "|   18 |  77.78%"}
	excluded := expectation{sent: 1, rcv: 1, avg: 5.457, tsum2: 29.778849, restoredRow: "|    2 |   0.00%"}

	for _, test := range []struct {
		name          string
		status        globalping.TestStatus
		failureSource globalping.FailureSource
		stats         json.RawMessage
		timings       json.RawMessage
		label         string
		expected      expectation
	}{
		{
			name:          "target",
			status:        globalping.TestStatusFailed,
			failureSource: globalping.FailureSourceTarget,
			stats:         partialStats,
			timings:       partialTimings,
			label:         "Target error",
			expected:      counted,
		},
		{
			name:     "missing source",
			status:   globalping.TestStatusFailed,
			stats:    partialStats,
			timings:  partialTimings,
			label:    "Error",
			expected: counted,
		},
		{
			name:          "resolver",
			status:        globalping.TestStatusFailed,
			failureSource: globalping.FailureSourceResolver,
			stats:         partialStats,
			timings:       partialTimings,
			label:         "Resolver error",
			expected:      excluded,
		},
		{
			name:          "internal",
			status:        globalping.TestStatusFailed,
			failureSource: globalping.FailureSourceInternal,
			stats:         partialStats,
			timings:       partialTimings,
			label:         "Internal error",
			expected:      excluded,
		},
		{
			name:     "offline",
			status:   globalping.TestStatusOffline,
			label:    "Probe offline",
			expected: excluded,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			first := createPingMeasurement_MultipleProbes(measurementID1)
			first.Results = first.Results[:2]
			first.ProbesCount = len(first.Results)
			ctx := createDefaultContext("ping")
			ctx.Infinite = true
			ctx.Packets = 16
			w := new(bytes.Buffer)
			printer := NewPrinter(nil, w, w)
			printer.DisableStyling()
			run := newPingTestRun(ctx, nil)
			viewer := NewViewer(ctx, printer)

			_, err := outputPing(viewer, run, ctx, first)
			require.NoError(t, err)
			assert.True(t, ctx.Table)
			second := createPingMeasurement_MultipleProbes(measurementID2)
			second.Results = second.Results[:2]
			second.ProbesCount = len(second.Results)
			second.Results[1].Result.Status = test.status
			second.Results[1].Result.FailureSource = test.failureSource
			second.Results[1].Result.RawOutput = "probe failed"
			second.Results[1].Result.StatsRaw = test.stats
			second.Results[1].Result.TimingsRaw = test.timings
			run.Add(measurementID2, defaultCurrentTime)

			failedOutput, err := outputPing(viewer, run, ctx, second)
			require.NoError(t, err)
			assert.Contains(t, failedOutput, "--- "+test.label+" ---")
			assert.Equal(t, test.expected.sent, run.completed[1].Sent)
			assert.Equal(t, test.expected.rcv, run.completed[1].Rcv)
			assert.Equal(t, test.expected.lost, run.completed[1].Lost)
			assert.InDelta(t, test.expected.avg, run.completed[1].Avg, 0.0001)
			assert.InDelta(t, test.expected.tsum2, run.completed[1].Tsum2, 0.0001)

			thirdMeasurementID := "3sZfUs3cnzGz1I20"
			third := createPingMeasurement_MultipleProbes(thirdMeasurementID)
			third.Results = third.Results[:2]
			third.ProbesCount = len(third.Results)
			run.Add(thirdMeasurementID, defaultCurrentTime)

			finishedResult := third.Results[1].Result
			third.Status = globalping.MeasurementStatusInProgress
			third.Results[1].Result = globalping.ProbeResult{Status: globalping.TestStatusInProgress}

			for range 2 {
				pendingOutput, pendingErr := outputPing(viewer, run, ctx, third)
				require.NoError(t, pendingErr)
				assert.Contains(t, pendingOutput, "--- "+test.label+" ---")
				assert.Equal(t, test.expected.sent, run.completed[1].Sent)
				assert.Equal(t, test.expected.rcv, run.completed[1].Rcv)
			}

			third.Status = globalping.MeasurementStatusFinished
			third.Results[1].Result = finishedResult

			restoredOutput, err := outputPing(viewer, run, ctx, third)
			require.NoError(t, err)
			assert.NotContains(t, restoredOutput, test.label)
			assert.Contains(t, restoredOutput, test.expected.restoredRow)
			assert.Equal(t, test.expected.sent+1, run.completed[1].Sent)
		})
	}
}

func Test_OutputInfinite_MultipleProbesShowsFailedAndOfflineStatusRows(t *testing.T) {
	measurement := createPingMeasurement_MultipleProbes(measurementID1)
	measurement.Results[1].Result.Status = globalping.TestStatusFailed
	measurement.Results[1].Result.FailureSource = globalping.FailureSourceInternal
	measurement.Results[1].Result.RawOutput = "internal details"
	measurement.Results[1].Result.StatsRaw = nil
	measurement.Results[1].Result.TimingsRaw = nil
	measurement.Results[2].Result.Status = globalping.TestStatusOffline
	measurement.Results[2].Result.RawOutput = "offline details"
	measurement.Results[2].Result.StatsRaw = nil
	measurement.Results[2].Result.TimingsRaw = nil
	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	ctx.Packets = 16
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)

	output, err := outputPing(viewer, run, ctx, measurement)

	require.NoError(t, err)
	assert.Contains(t, output, "--- Internal error ---")
	assert.Contains(t, output, "--- Probe offline ---")
	assert.NotContains(t, output, "internal details")
	assert.NotContains(t, output, "offline details")
	assert.Equal(t, 0, run.completed[1].Sent)
	assert.Equal(t, 0, run.completed[1].Rcv)
	assert.Equal(t, 0, run.completed[1].Lost)
	assert.Equal(t, 0, run.completed[2].Sent)
	assert.Equal(t, 0, run.completed[2].Rcv)
	assert.Equal(t, 0, run.completed[2].Lost)
}

func Test_OutputInfinite_MultipleProbes_MultipleCalls(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(500 * time.Millisecond)).AnyTimes()

	measurement := createPingMeasurement_MultipleProbes(measurementID1)
	measurement.Status = globalping.MeasurementStatusInProgress
	measurement.Results[0].Result.Status = globalping.TestStatusInProgress
	measurement.Results[0].Result.RawOutput = `PING  (146.75.73.229) 56(84) bytes of data.`
	measurement.Results[0].Result.StatsRaw = nil
	measurement.Results[0].Result.TimingsRaw = nil

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, utilsMock)
	viewer := NewViewer(ctx, printer)

	// Call 1
	expectedOutput := `Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    0 |   0.00% |        - |        - |        - |        -
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    1 |   0.00% |  5.46 ms |  5.46 ms |  5.46 ms |  5.46 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    1 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`
	_, err := outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	expectedStats := []*MeasurementStats{
		NewMeasurementStats(),
		NewMeasurementStats(),
		NewMeasurementStats(),
	}
	assertMeasurementStats(t, expectedStats[0], run.completed[0])
	assertMeasurementStats(t, expectedStats[1], run.completed[1])
	assertMeasurementStats(t, expectedStats[2], run.completed[2])

	measurement.Results[0].Result.RawOutput = `PING  (146.75.73.229) 56(84) bytes of data.
64 bytes from 146.75.73.229 (146.75.73.229): icmp_seq=1 ttl=52 time=17.6 ms
no answer yet for icmp_seq=2`

	// Call 2
	expectedOutput += "\033[4A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    2 |  50.00% |  17.6 ms |  17.6 ms |  17.6 ms |  17.6 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    1 |   0.00% |  5.46 ms |  5.46 ms |  5.46 ms |  5.46 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    1 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`

	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	assertMeasurementStats(t, expectedStats[0], run.completed[0])
	assertMeasurementStats(t, expectedStats[1], run.completed[1])
	assertMeasurementStats(t, expectedStats[2], run.completed[2])

	measurement.Status = globalping.MeasurementStatusFinished
	measurement.Results[0].Result.Status = globalping.TestStatusFinished
	measurement.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=17.6 ms
no answer yet for icmp_seq=2
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=30 time=17.3 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=10 time=17.0 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 2002ms
rtt min/avg/max/mdev = 17.006/17.333/17.648/0.321 ms`
	measurement.Results[0].Result.StatsRaw = json.RawMessage(`{"min":17.006,"avg":17.333,"max":17.648,"total":3,"rcv":3,"drop":0,"loss":0,"mdev":0.321}`)
	measurement.Results[0].Result.TimingsRaw = json.RawMessage(`[{"ttl":60,"rtt":17.6},{"ttl":30,"rtt":17.3},{"ttl":10,"rtt":17}]`)

	// Call 3
	expectedOutput += "\033[4A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    3 |   0.00% |  17.0 ms |  17.0 ms |  17.3 ms |  17.6 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    1 |   0.00% |  5.46 ms |  5.46 ms |  5.46 ms |  5.46 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    1 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`

	_, err = outputPing(viewer, run, ctx, measurement)
	assert.NoError(t, err)

	expectedStats = []*MeasurementStats{
		{Sent: 3, Rcv: 3, Lost: 0, Loss: 0, Last: 17, Min: 17.006, Avg: 17.333, Max: 17.648, Tsum: 51.999, Tsum2: 901.60779, Mdev: 0.321},
		{Sent: 1, Rcv: 1, Lost: 0, Loss: 0, Last: 5.46, Min: 5.457, Avg: 5.457, Max: 5.457, Tsum: 5.457, Tsum2: 29.778849},
		{Sent: 1, Rcv: 1, Lost: 0, Loss: 0, Last: 4.07, Min: 4.069, Avg: 4.069, Max: 4.069, Tsum: 4.069, Tsum2: 16.556761},
	}
	assertMeasurementStats(t, expectedStats[0], run.completed[0])
	assertMeasurementStats(t, expectedStats[1], run.completed[1])
	assertMeasurementStats(t, expectedStats[2], run.completed[2])

	// Call 4
	measurement2 := createPingMeasurement_MultipleProbes(measurementID2)
	measurement2.Results[0].Result.RawOutput = measurement.Results[0].Result.RawOutput
	measurement2.Results[0].Result.StatsRaw = measurement.Results[0].Result.StatsRaw
	measurement2.Results[0].Result.TimingsRaw = measurement.Results[0].Result.TimingsRaw

	run.Add(measurementID2, defaultCurrentTime.Add(1*time.Millisecond))

	_, err = outputPing(viewer, run, ctx, measurement2)
	assert.NoError(t, err)

	expectedStats = []*MeasurementStats{
		{Sent: 6, Rcv: 6, Lost: 0, Loss: 0, Last: 17, Min: 17.006, Avg: 17.333, Max: 17.648, Tsum: 103.998, Tsum2: 1803.21558, Mdev: 0.321},
		{Sent: 2, Rcv: 2, Lost: 0, Loss: 0, Last: 5.46, Min: 5.457, Avg: 5.457, Max: 5.457, Tsum: 10.914, Tsum2: 59.557698},
		{Sent: 2, Rcv: 2, Lost: 0, Loss: 0, Last: 4.07, Min: 4.069, Avg: 4.069, Max: 4.069, Tsum: 8.138, Tsum2: 33.113522},
	}
	assertMeasurementStats(t, expectedStats[0], run.completed[0])
	assertMeasurementStats(t, expectedStats[1], run.completed[1])
	assertMeasurementStats(t, expectedStats[2], run.completed[2])

	expectedOutput += "\033[4A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    6 |   0.00% |  17.0 ms |  17.0 ms |  17.3 ms |  17.6 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    2 |   0.00% |  5.46 ms |  5.46 ms |  5.46 ms |  5.46 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    2 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`
	assert.Equal(t, expectedOutput, w.String())
}

func Test_OutputInfinite_MultipleProbes_MultipleConcurrentCalls(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(500 * time.Millisecond)).AnyTimes()

	// Call 1
	measurement1 := createPingMeasurement_MultipleProbes(measurementID1)
	measurement1.Status = globalping.MeasurementStatusInProgress
	measurement1.Results[0].Result.Status = globalping.TestStatusInProgress
	measurement1.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=10 ms`
	measurement1.Results[0].Result.StatsRaw = nil
	measurement1.Results[0].Result.TimingsRaw = nil
	measurement1.Results[1].Result.Status = globalping.TestStatusInProgress
	measurement1.Results[1].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.`
	measurement1.Results[1].Result.StatsRaw = nil
	measurement1.Results[1].Result.TimingsRaw = nil

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, utilsMock)
	viewer := NewViewer(ctx, printer)

	expectedOutput := `Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    1 |   0.00% |  10.0 ms |  10.0 ms |  10.0 ms |  10.0 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    0 |   0.00% |        - |        - |        - |        -
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    1 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`

	_, err := outputPing(viewer, run, ctx, measurement1)
	assert.NoError(t, err)

	// Call 2
	measurement2 := createPingMeasurement_MultipleProbes(measurementID2)
	measurement2.Status = globalping.MeasurementStatusInProgress
	measurement2.Results[0].Result.Status = globalping.TestStatusInProgress
	measurement2.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.`
	measurement2.Results[0].Result.StatsRaw = nil
	measurement2.Results[0].Result.TimingsRaw = nil
	measurement2.Results[1].Result.Status = globalping.TestStatusInProgress
	measurement2.Results[1].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=20 ms`
	measurement2.Results[1].Result.StatsRaw = nil
	measurement2.Results[1].Result.TimingsRaw = nil
	run.Add(measurementID2, defaultCurrentTime.Add(1*time.Millisecond))
	ctx.MeasurementsCreated = 2

	expectedOutput += "\033[4A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    1 |   0.00% |  10.0 ms |  10.0 ms |  10.0 ms |  10.0 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    1 |   0.00% |  20.0 ms |  20.0 ms |  20.0 ms |  20.0 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    2 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
Consuming ~360 API credits/minute.
`

	_, err = outputPing(viewer, run, ctx, measurement2)
	assert.NoError(t, err)

	// Call 3
	measurement1.Results[1].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=20 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=30 time=25 ms`

	expectedOutput += "\033[5A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    1 |   0.00% |  10.0 ms |  10.0 ms |  10.0 ms |  10.0 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    3 |   0.00% |  20.0 ms |  20.0 ms |  21.7 ms |  25.0 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    2 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
Consuming ~360 API credits/minute.
`

	_, err = outputPing(viewer, run, ctx, measurement1)
	assert.NoError(t, err)

	// Call 4
	measurement1.Status = globalping.MeasurementStatusFinished
	measurement1.Results[0].Result.Status = globalping.TestStatusFinished
	measurement1.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=10 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=30 time=15 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=30 time=25 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 100ms
rtt min/avg/max/mdev = 10/15/25/5 ms`
	measurement1.Results[0].Result.StatsRaw = json.RawMessage(`{"min":10,"avg":16.667,"max":25,"total":3,"rcv":3,"drop":0,"loss":0,"mdev":6.236}`)
	measurement1.Results[0].Result.TimingsRaw = json.RawMessage(`[{"ttl":60,"rtt":10},{"ttl":30,"rtt":15},{"ttl":30,"rtt":25}]`)
	measurement1.Results[1].Result.Status = globalping.TestStatusFinished
	measurement1.Results[1].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=20 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=30 time=25 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=30 time=30 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 200ms
rtt min/avg/max/mdev = 20/25/30/5 ms`
	measurement1.Results[1].Result.StatsRaw = json.RawMessage(`{"min":20,"avg":25,"max":30,"total":3,"rcv":3,"drop":0,"loss":0,"mdev":4.082}`)
	measurement1.Results[1].Result.TimingsRaw = json.RawMessage(`[{"ttl":60,"rtt":20},{"ttl":30,"rtt":25},{"ttl":30,"rtt":30}]`)

	expectedOutput += "\033[5A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    3 |   0.00% |  25.0 ms |  10.0 ms |  16.7 ms |  25.0 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    4 |   0.00% |  20.0 ms |  20.0 ms |  23.8 ms |  30.0 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    2 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
Consuming ~360 API credits/minute.
`

	_, err = outputPing(viewer, run, ctx, measurement1)
	assert.NoError(t, err)

	// Call 5
	measurement2.Results[0].Result.Status = globalping.TestStatusFinished
	measurement2.Results[0].Result.RawOutput = `PING jsdelivr.map.fastly.net (151.101.1.229) 56(84) bytes of data.
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=1 ttl=60 time=10 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=2 ttl=30 time=15 ms
64 bytes from 151.101.1.229 (151.101.1.229): icmp_seq=3 ttl=30 time=25 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 100ms
rtt min/avg/max/mdev = 10/15/25/5 ms`
	measurement2.Results[0].Result.StatsRaw = json.RawMessage(`{"min":10,"avg":16.667,"max":25,"total":3,"rcv":3,"drop":0,"loss":0,"mdev":6.236}`)
	measurement2.Results[0].Result.TimingsRaw = json.RawMessage(`[{"ttl":60,"rtt":10},{"ttl":30,"rtt":15},{"ttl":30,"rtt":25}]`)

	_, err = outputPing(viewer, run, ctx, measurement2)
	assert.NoError(t, err)

	expectedOutput += "\033[5A\033[0J" +
		`Location                                       | Sent |    Loss |     Last |      Min |      Avg |      Max
London, GB, EU, OVH SAS (AS0)                  |    6 |   0.00% |  25.0 ms |  10.0 ms |  16.7 ms |  25.0 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    4 |   0.00% |  20.0 ms |  20.0 ms |  23.8 ms |  30.0 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    2 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
Consuming ~360 API credits/minute.
`
	assert.Equal(t, expectedOutput, w.String())
}

func Test_OutputInfinite_MultipleProbes(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	measurement := createPingMeasurement_MultipleProbes(measurementID1)

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(500 * time.Millisecond)).AnyTimes()

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	run := newPingTestRun(ctx, utilsMock)
	v := NewViewer(ctx, NewPrinter(nil, w, w))
	_, err := outputPing(v, run, ctx, measurement)
	assert.NoError(t, err)

	expectedOutput := "\033[96mLocation                                      \033[0m | \033[96mSent\033[0m | \033[96m   Loss\033[0m | \033[96m    Last\033[0m | \033[96m     Min\033[0m | \033[96m     Avg\033[0m | \033[96m     Max\033[0m" +
		`
London, GB, EU, OVH SAS (AS0)                  |    1 |   0.00% |  0.77 ms |  0.77 ms |  0.77 ms |  0.77 ms
Falkenstein, DE, EU, Hetzner Online GmbH (AS0) |    1 |   0.00% |  5.46 ms |  5.46 ms |  5.46 ms |  5.46 ms
Nuremberg, DE, EU, Hetzner Online GmbH (AS0)   |    1 |   0.00% |  4.07 ms |  4.07 ms |  4.07 ms |  4.07 ms
`
	assert.Equal(t, expectedOutput, w.String())
	assertMeasurementStatsSlice(t,
		[]*MeasurementStats{
			{Sent: 1, Rcv: 1, Lost: 0, Loss: 0, Last: 0.77, Min: 0.77, Avg: 0.77, Max: 0.77, Tsum: 0.77, Tsum2: 0.5929},
			{Sent: 1, Rcv: 1, Lost: 0, Loss: 0, Last: 5.46, Min: 5.457, Avg: 5.457, Max: 5.457, Tsum: 5.457, Tsum2: 29.778849},
			{Sent: 1, Rcv: 1, Lost: 0, Loss: 0, Last: 4.07, Min: 4.069, Avg: 4.069, Max: 4.069, Tsum: 4.069, Tsum2: 16.556761},
		},
		run.completed,
	)
}

func Test_OutputInfinite_MultipleProbes_All_Failed(t *testing.T) {
	measurement := createPingMeasurement_MultipleProbes(measurementID1)
	measurement.Status = globalping.MeasurementStatusFinished

	for i := range measurement.Results {
		measurement.Results[i].Result.Status = globalping.TestStatusFailed
		measurement.Results[i].Result.RawOutput = `ping: cdn.jsdelivr.net.xc: Name or service not known`
		measurement.Results[i].Result.StatsRaw = nil
		measurement.Results[i].Result.TimingsRaw = nil
	}

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	v := NewViewer(ctx, printer)
	_, err := outputPing(v, run, ctx, measurement)

	assert.Equal(t, "all probes failed", err.Error())
	assert.Equal(t, `> London, GB, EU, OVH SAS (AS0) — Error
ping: cdn.jsdelivr.net.xc: Name or service not known
> Falkenstein, DE, EU, Hetzner Online GmbH (AS0) — Error
ping: cdn.jsdelivr.net.xc: Name or service not known
> Nuremberg, DE, EU, Hetzner Online GmbH (AS0) — Error
ping: cdn.jsdelivr.net.xc: Name or service not known
`, w.String())

	assert.Nil(t, run.completed)
}

func Test_OutputInfinite_SingleProbe_Offline(t *testing.T) {
	measurement := createPingMeasurement(measurementID1)
	measurement.Status = globalping.MeasurementStatusFinished
	measurement.Results[0].Result.Status = globalping.TestStatusOffline
	measurement.Results[0].Result.RawOutput = `This probe is currently offline. Please try again later.`

	ctx := createDefaultContext("ping")
	ctx.Infinite = true
	w := new(bytes.Buffer)
	printer := NewPrinter(nil, w, w)
	printer.DisableStyling()
	run := newPingTestRun(ctx, nil)
	viewer := NewViewer(ctx, printer)
	_, err := outputPing(viewer, run, ctx, measurement)

	assert.Equal(t, "all probes failed", err.Error())
	assert.Equal(t,
		`> Berlin, DE, EU, Deutsche Telekom AG (AS3320) — Probe offline
This probe is currently offline. Please try again later.
`,
		w.String(),
	)
	assert.Nil(t, run.completed)
}

func Test_ParsePingRawOutput_Full(t *testing.T) {
	ctx := createDefaultContext("ping")
	ctx.Protocol = "ICMP"

	hm := ctx.History.Find(measurementID1)
	m := &globalping.ProbeMeasurement{
		Result: globalping.ProbeResult{
			RawOutput: `PING cdn.jsdelivr.net (142.250.65.174) 56(84) bytes of data.
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=1 ttl=59 time=1.06 ms
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=2 ttl=59 time=1.10 ms
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=3 ttl=59 time=1.11 ms

---  ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 1002ms
rtt min/avg/max/mdev = 1.061/1.090/1.108/0.020 ms`,
		},
	}

	res := parsePingRawOutput(ctx.Protocol, hm.StartedAt, nil, m, -1)
	assert.Equal(t, "142.250.65.174", res.Address)
	assert.Equal(t, "56(84)", res.BytesOfData)
	assert.Nil(t, res.RawPacketLines)
	assert.Equal(t, []globalping.PingTiming{
		{RTT: 1.06, TTL: pointerTo(59)},
		{RTT: 1.10, TTL: pointerTo(59)},
		{RTT: 1.11, TTL: pointerTo(59)},
	}, res.Timings)
	assertMeasurementStats(t, &MeasurementStats{
		Sent:  3,
		Rcv:   3,
		Lost:  0,
		Loss:  0,
		Last:  1.11,
		Min:   1.06,
		Avg:   1.09,
		Max:   1.11,
		Tsum:  3.2700,
		Tsum2: 3.5657,
		Mdev:  0.0216,
		Time:  1002,
	}, res.Stats)
}

func Test_ParsePingRawOutput_Full_TCP(t *testing.T) {
	ctx := createDefaultContext("ping")
	ctx.Protocol = "TCP"

	hm := ctx.History.Find(measurementID1)
	m := &globalping.ProbeMeasurement{
		Result: globalping.ProbeResult{
			RawOutput: `PING jsdelivr.com (104.21.23.24) on port 80.
Reply from jsdelivr.com (104.21.23.24) on port 80: tcp_conn=1 time=29.2 ms
Reply from jsdelivr.com (104.21.23.24) on port 80: tcp_conn=2 time=29.0 ms
Reply from jsdelivr.com (104.21.23.24) on port 80: tcp_conn=3 time=28.9 ms

--- jsdelivr.com (104.21.23.24) ping statistics ---
3 packets transmitted, 3 received, 0% packet loss, time 1038 ms
rtt min/avg/max/mdev = 28.915/29.034/29.225/0.136 ms`,
		},
	}

	res := parsePingRawOutput(ctx.Protocol, hm.StartedAt, nil, m, -1)
	assert.Equal(t, "104.21.23.24", res.Address)
	assert.Equal(t, "", res.BytesOfData)
	assert.Nil(t, res.RawPacketLines)
	assert.Equal(t, []globalping.PingTiming{
		{RTT: 29.2},
		{RTT: 29.0},
		{RTT: 28.9},
	}, res.Timings)
	assertMeasurementStats(t, &MeasurementStats{
		Sent:  3,
		Rcv:   3,
		Lost:  0,
		Loss:  0,
		Last:  28.9,
		Min:   28.9,
		Avg:   29.0333,
		Max:   29.2,
		Tsum:  87.1,
		Tsum2: 2528.85,
		Mdev:  0.1247,
		Time:  1038,
	}, res.Stats)
}

func Test_ParsePingRawOutput_NoStats(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(100 * time.Millisecond))

	ctx := createDefaultContext("ping")
	ctx.Protocol = "ICMP"

	hm := ctx.History.Find(measurementID1)

	m := &globalping.ProbeMeasurement{
		Result: globalping.ProbeResult{
			RawOutput: `PING  (142.250.65.174) 56(84) bytes of data.
no answer yet for icmp_seq=1
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=1 ttl=59 time=1.06 ms
no answer yet for icmp_seq=2
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=2 ttl=59 time=1.10 ms
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=3 ttl=59 time=1.11 ms
no answer yet for icmp_seq=4`,
		},
	}
	res := parsePingRawOutput(ctx.Protocol, hm.StartedAt, utilsMock.Now, m, -1)
	assert.Equal(t, "142.250.65.174", res.Address)
	assert.Equal(t, "56(84)", res.BytesOfData)
	assert.Nil(t, res.RawPacketLines)
	assert.Equal(t, []globalping.PingTiming{
		{RTT: 1.06, TTL: pointerTo(59)},
		{RTT: 1.10, TTL: pointerTo(59)},
		{RTT: 1.11, TTL: pointerTo(59)},
	}, res.Timings)
	assertMeasurementStats(t, &MeasurementStats{
		Sent:  4,
		Rcv:   3,
		Lost:  1,
		Loss:  25,
		Last:  1.11,
		Min:   1.06,
		Avg:   1.09,
		Max:   1.11,
		Tsum:  3.2700,
		Tsum2: 3.5657,
		Mdev:  0.0216,
		Time:  100,
	}, res.Stats)
}

func Test_ParsePingRawOutput_NoStats_WithStartIncmpSeq(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(100 * time.Millisecond))

	ctx := createDefaultContext("ping")
	ctx.Protocol = "ICMP"

	hm := ctx.History.Find(measurementID1)

	m := &globalping.ProbeMeasurement{
		Result: globalping.ProbeResult{
			RawOutput: `PING  (142.250.65.174) 56(84) bytes of data.
no answer yet for icmp_seq=1
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=1 ttl=59 time=1.06 ms
no answer yet for icmp_seq=2
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=2 ttl=59 time=1.10 ms
64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=3 ttl=59 time=1.11 ms
no answer yet for icmp_seq=4`,
		},
	}
	res := parsePingRawOutput(ctx.Protocol, hm.StartedAt, utilsMock.Now, m, 4)
	assert.Equal(t, "142.250.65.174", res.Address)
	assert.Equal(t, "56(84)", res.BytesOfData)
	assert.Equal(t, []string{
		"no answer yet for icmp_seq=5",
		"64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=5 ttl=59 time=1.06 ms",
		"no answer yet for icmp_seq=6",
		"64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=6 ttl=59 time=1.10 ms",
		"64 bytes from lga25s71-in-f14.1e100.net (142.250.65.174): icmp_seq=7 ttl=59 time=1.11 ms",
		"no answer yet for icmp_seq=8",
	}, res.RawPacketLines)
	assert.Equal(t, []globalping.PingTiming{
		{RTT: 1.06, TTL: pointerTo(59)},
		{RTT: 1.10, TTL: pointerTo(59)},
		{RTT: 1.11, TTL: pointerTo(59)},
	}, res.Timings)
	assertMeasurementStats(t, &MeasurementStats{
		Sent:  4,
		Rcv:   3,
		Lost:  1,
		Loss:  25,
		Last:  1.11,
		Min:   1.06,
		Avg:   1.09,
		Max:   1.11,
		Tsum:  3.27,
		Tsum2: 3.5657,
		Mdev:  0.0216,
		Time:  100,
	}, res.Stats)
}

// Happens using --from AS58404
func Test_ParsePingRawOutput_WithRedirect(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	utilsMock := utilsMocks.NewMockUtils(ctrl)
	utilsMock.EXPECT().Now().Return(defaultCurrentTime.Add(100 * time.Millisecond))

	ctx := createDefaultContext("ping")
	ctx.Protocol = "ICMP"

	hm := ctx.History.Find(measurementID1)

	m := &globalping.ProbeMeasurement{
		Result: globalping.ProbeResult{
			RawOutput: `PING  (104.18.187.31) 56(84) bytes of data.
From goldenfast.net (103.102.153.1): icmp_seq=1 Redirect Host(New nexthop: goldenfast.net (43.252.139.2))
64 bytes from 104.18.187.31 (104.18.187.31): icmp_seq=1 ttl=59 time=0.558 ms
From goldenfast.net (103.102.153.1): icmp_seq=2 Redirect Host(New nexthop: goldenfast.net (43.252.139.2))
64 bytes from 104.18.187.31 (104.18.187.31): icmp_seq=2 ttl=59 time=0.705 ms`,
		},
	}
	res := parsePingRawOutput(ctx.Protocol, hm.StartedAt, utilsMock.Now, m, 0)
	assert.Equal(t, "104.18.187.31", res.Address)
	assert.Equal(t, "56(84)", res.BytesOfData)
	assert.Equal(t, []string{
		"From goldenfast.net (103.102.153.1): icmp_seq=1 Redirect Host(New nexthop: goldenfast.net (43.252.139.2))",
		"64 bytes from 104.18.187.31 (104.18.187.31): icmp_seq=1 ttl=59 time=0.558 ms",
		"From goldenfast.net (103.102.153.1): icmp_seq=2 Redirect Host(New nexthop: goldenfast.net (43.252.139.2))",
		"64 bytes from 104.18.187.31 (104.18.187.31): icmp_seq=2 ttl=59 time=0.705 ms",
	}, res.RawPacketLines)
	assert.Equal(t, []globalping.PingTiming{
		{RTT: 0.558, TTL: pointerTo(59)},
		{RTT: 0.705, TTL: pointerTo(59)},
	}, res.Timings)
	assertMeasurementStats(t, &MeasurementStats{
		Sent:  2,
		Rcv:   2,
		Lost:  0,
		Loss:  0,
		Last:  0.705,
		Min:   0.558,
		Avg:   0.6315,
		Max:   0.705,
		Tsum:  1.263,
		Tsum2: 0.8083,
		Mdev:  0.0735,
		Time:  100,
	}, res.Stats)
}

func Test_ComputeMdev(t *testing.T) {
	rtt1 := 10.0
	rtt2 := 10.0
	rtt3 := 30.0
	rtt4 := 30.0
	tsum := rtt1 + rtt2 + rtt3 + rtt4
	tsum2 := rtt1*rtt1 + rtt2*rtt2 + rtt3*rtt3 + rtt4*rtt4
	avg := tsum / 4
	mdev := computeMdev(tsum, tsum2, 4, avg)
	assert.InDelta(t, 10.0, mdev, 0.0001)
}

func assertMeasurementStats(t *testing.T, expected *MeasurementStats, actual *MeasurementStats) {
	assert.Equal(t, expected.Sent, actual.Sent, "Sent")
	assert.Equal(t, expected.Rcv, actual.Rcv, "Rcv")
	assert.Equal(t, expected.Lost, actual.Lost, "Lost")
	assert.InDelta(t, expected.Loss, actual.Loss, 0.0001, "Loss")
	assert.Equal(t, expected.Last, actual.Last, "Last")
	assert.Equal(t, expected.Min, actual.Min, "Min")
	assert.InDelta(t, expected.Avg, actual.Avg, 0.0001, "Avg")
	assert.Equal(t, expected.Max, actual.Max, "Max")
	assert.Equal(t, expected.Time, actual.Time, "Time")
	assert.InDelta(t, expected.Tsum, actual.Tsum, 0.0001, "Tsum")
	assert.InDelta(t, expected.Tsum2, actual.Tsum2, 0.0001, "Tsum2")
	assert.InDelta(t, expected.Mdev, actual.Mdev, 0.0001, "Mdev")
}

func assertMeasurementStatsSlice(t *testing.T, expected []*MeasurementStats, actual []*MeasurementStats) {
	t.Helper()
	require.Len(t, actual, len(expected))

	for i := range expected {
		assertMeasurementStats(t, expected[i], actual[i])
	}
}

func Test_OutputInfinite_LateOlderResultPreservesNewerStatus(t *testing.T) {
	for _, newerStatus := range []globalping.TestStatus{globalping.TestStatusFinished, globalping.TestStatusFailed, globalping.TestStatusOffline} {
		t.Run(string(newerStatus), func(t *testing.T) {
			ctx := createDefaultContext("ping")
			ctx.Infinite = true
			ctx.Packets = 16
			printer := NewPrinter(nil, new(bytes.Buffer), new(bytes.Buffer))
			printer.DisableStyling()
			run := newPingTestRun(ctx, nil)
			v := &viewer{ctx: ctx, printer: printer}

			older := createPingMeasurement_MultipleProbes(measurementID1)
			older.Status = globalping.MeasurementStatusInProgress
			older.Results[1].Result = globalping.ProbeResult{Status: globalping.TestStatusInProgress}
			_, err := outputPing(v, run, ctx, older)
			require.NoError(t, err)

			newer := createPingMeasurement_MultipleProbes(measurementID2)
			newer.Results[0].Result.StatsRaw = json.RawMessage(`{"min":20,"avg":20,"max":20,"total":1,"rcv":1,"drop":0,"loss":0}`)
			newer.Results[0].Result.TimingsRaw = json.RawMessage(`[{"rtt":20}]`)
			newer.Results[1].Result.Status = newerStatus
			newer.Results[1].Result.FailureSource = globalping.FailureSourceInternal
			run.Add(measurementID2, defaultCurrentTime)
			_, err = outputPing(v, run, ctx, newer)
			require.NoError(t, err)
			assert.Len(t, run.rounds, 2)
			assert.Equal(t, 20.0, run.aggregatePending(run.completed[0], 0).Last)

			// A newer completed round without replies must preserve the last available RTT,
			// including when its state is compacted with the preceding completed round.
			withoutReplies := createPingMeasurement_MultipleProbes("without-replies")
			withoutReplies.Results[0].Result.StatsRaw = json.RawMessage(`{"total":16,"rcv":0,"drop":16,"loss":100}`)
			withoutReplies.Results[0].Result.TimingsRaw = nil
			withoutReplies.Results[1].Result = newer.Results[1].Result
			run.Add(withoutReplies.ID, defaultCurrentTime)
			prepared, err := run.Update(withoutReplies, false, 1)
			require.NoError(t, err)
			assert.Equal(t, 20.0, prepared.probes[0].stats.Last)
			assert.Len(t, run.rounds, 2)

			older.Results[0].Result.StatsRaw = json.RawMessage(`{"min":10,"avg":10,"max":10,"total":1,"rcv":1,"drop":0,"loss":0}`)
			older.Results[0].Result.TimingsRaw = json.RawMessage(`[{"rtt":10}]`)
			older.Status = globalping.MeasurementStatusFinished
			older.Results[1].Result = createPingMeasurement_MultipleProbes(measurementID1).Results[1].Result

			if newerStatus == globalping.TestStatusFinished {
				older.Results[1].Result.Status = globalping.TestStatusFailed
				older.Results[1].Result.FailureSource = globalping.FailureSourceTarget
			}

			output, err := outputPing(v, run, ctx, older)
			require.NoError(t, err)
			assert.Empty(t, run.rounds)
			assert.Equal(t, 20.0, run.aggregatePending(run.completed[0], 0).Last)
			assert.Contains(t, output, "20.0 ms")

			switch newerStatus {
			case globalping.TestStatusFinished:
				assert.NotContains(t, output, "error")
			case globalping.TestStatusFailed:
				assert.Contains(t, output, "--- Internal error ---")
			case globalping.TestStatusOffline:
				assert.Contains(t, output, "--- Probe offline ---")
			}
		})
	}
}
