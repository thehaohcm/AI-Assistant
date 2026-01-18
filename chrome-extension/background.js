
// Configuration
const BACKEND_URL = "http://localhost:8080";

// 1. Setup Alarm Trigger (Heartbeat)
chrome.runtime.onInstalled.addListener(() => {
    console.log("MindVault Installed");
    chrome.alarms.create("check_schedule", { periodInMinutes: 1 }); // Check every minute for demo
});

chrome.alarms.onAlarm.addListener((alarm) => {
    if (alarm.name === "check_schedule") {
        checkBackendForTasks();
    }
});

// 2. Manual Trigger from Popup
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
    if (request.action === "check_schedule_now") {
        checkBackendForTasks();
    }
});

// 3. Core Logic: Polling Backend
async function checkBackendForTasks() {
    try {
        const response = await fetch(`${BACKEND_URL}/next-task`);
        const data = await response.json();

        if (data.has_task) {
            // Show Notification
            chrome.notifications.create(`task-${Date.now()}`, {
                type: "basic",
                iconUrl: "icons/icon128.png", // Make sure this file exists!
                title: data.task_type === "vocab" ? "Vocabulary Review" : "New Insight",
                message: data.summary,
                buttons: [{ title: "Review Now" }, { title: "Snooze" }],
                priority: 2
            });
        }
    } catch (err) {
        console.error("Backend unreachable", err);
    }
}

// 4. Handle Notification Clicks
chrome.notifications.onButtonClicked.addListener((notifId, btnIdx) => {
    if (btnIdx === 0) {
        // User clicked "Review Now" -> Open a dedicated review page or popup
        // For now, we just log it. In production, open a new tab:
        // chrome.tabs.create({ url: "review.html" });
        console.log("User accepted review task");
    }
});