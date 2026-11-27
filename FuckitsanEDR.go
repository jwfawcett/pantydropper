package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// helper function to check multiple process names
func isAnyProcessRunning(processNames []string) (string, bool, error) {
	cmd := exec.Command("tasklist")
	output, err := cmd.Output()
	if err != nil {
		return "", false, err
	}

	tasklistOutput := strings.ToLower(string(output))

	for _, name := range processNames {
		if strings.Contains(tasklistOutput, strings.ToLower(name)) {
			return name, true, nil
		}
	}

	return "", false, nil
}

// Elastic EDR
func checkBeatsGroup() {
	beats := []string{
		"winlogbeat.exe",
    	"elastic-agent.exe",
    	"elastic-endpoint.exe",
    	"filebeat.exe",
	}

	found, running, err := isAnyProcessRunning(beats)
	if err != nil {
		fmt.Println("Error checking Elastic group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Elastic group). Exiting program.\n", found)
		os.Exit(1)
	}
}

// Microsoft Defender for Endpoint and Microsoft Defender Antivirus
func checkOtherAgentsGroup() {
	agents := []string{
		"MsMpEng.exe",
		"MsSense.exe",
		"SenseIR.exe",
		"SenseNdr.exe",
		"SenseCncProxy.exe",
		"SenseSampleUploader.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking Microsoft group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Microsoft group). Exiting program.\n", found)
		os.Exit(1)
	}

// SentinelOne
func checkSentinelGroup() {
	agents := []string{
		"SentinelAgent.exe",
    	"SentinelAgentWorker.exe",
    	"SentinelServiceHost.exe",
    	"SentinelStaticEngine.exe",  
    	"LogProcessorService.exe",
    	"SentinelStaticEngineScanner.exe",
    	"SentinelHelperService.exe",
    	"SentinelBrowserNativeHost.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking SentinelOne group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (SentinelOne group). Exiting program.\n", found)
		os.Exit(1)
	}
// Tanium
func checkTaniumGroup() {
	agents := []string{
		"TaniumClient.exe",
		"TaniumCX.exe",
		"TaniumDetectEngine.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking Tanium group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Tanium group). Exiting program.\n", found)
		os.Exit(1)
	}

// TrendMicro Apex One
func checkTrendGroup() {
	agents := []string{
		"CETASvc.exe",
		"WSCommunicator.exe",
		"EndpointBasecamp.exe",
		"TmListen.exe",
		"Ntrtscan.exe",
		"TmWSCSvc.exe",
		"PccNTMon.exe",
		"TMBMSRV.exe",
		"CNTAoSMgr.exe",
		"TmCCSF.exe"
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking Trend group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Trend group). Exiting program.\n", found)
		os.Exit(1)
	}


// FortiEDR
func checkFortiGroup() {
	agents := []string{
		"fortiedr.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking FortiEDR group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (FortiEDR group). Exiting program.\n", found)
		os.Exit(1)
	}

// Trellix EDR
func checkTrellixGroup() {
	agents := []string{
		"xagt.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking Trellix group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Trellix group). Exiting program.\n", found)
		os.Exit(1)
	}

// Carbon Black EDR and Carbon Black Cloud
func checkCarbonGroup() {
	agents := []string{
		"cb.exe",
    	"RepMgr.exe",
    	"RepUtils.exe",
    	"RepUx.exe",
    	"RepWAV.exe",
    	"RepWSC.exe",
	}

	found, running, err := isAnyProcessRunning(agents)
	if err != nil {
		fmt.Println("Error checking Carbon group:", err)
		return
	}

	if running {
		fmt.Printf("Detected %s (Carbon group). Exiting program.\n", found)
		os.Exit(1)
	}

}

func main() {
	checkBeatsGroup()
	checkOtherAgentsGroup()
	checkSentinelGroup()
	checkTaniumGroup()
	checkTrendGroup() 
	checkFortiGroup()
	checkTrellixGroup()
	checkCarbonGroup()

	fmt.Println("No Endpoint Detection Found...Fuck Shit Up")
}

//Use Native API Calls for more stealth such as Process32First or Process32Next via golang.org/x/sys/windows
//Another 5HR3K Production SKU 1223b8c30a347321299611f873b449ad
