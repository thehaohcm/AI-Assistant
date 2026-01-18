document.addEventListener('DOMContentLoaded', () => {
    const BACKEND_URL = "http://localhost:8080";

    // --- Tab Switching Logic ---
    const tabs = document.querySelectorAll('.tabs button');
    tabs.forEach(tab => {
        tab.addEventListener('click', () => {
            // Remove active class from all
            document.querySelectorAll('.tabs button').forEach(b => b.classList.remove('active'));
            document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));

            // Activate clicked
            tab.classList.add('active');
            const viewId = tab.id.replace('tab-', 'view-');
            document.getElementById(viewId).classList.add('active');
        });
    });

    // --- USE CASE 1: Send Prompt (Ask AI) ---
    const btnSend = document.getElementById('btn-send');
    const outputDiv = document.getElementById('response-area');

    btnSend.addEventListener('click', async () => {
        const promptText = document.getElementById('prompt-input').value;
        const useMemory = document.getElementById('use-memory').checked;

        outputDiv.innerText = "Thinking...";

        try {
            const res = await fetch(`${BACKEND_URL}/ask`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ prompt: promptText, use_memory: useMemory })
            });

            const data = await res.json();
            outputDiv.innerText = data.answer;
        } catch (err) {
            outputDiv.innerText = "Error connecting to Brain: " + err.message;
        }
    });

    // --- USE CASE 2: Vocab Review ---
    const btnReview = document.getElementById('btn-trigger-review');
    btnReview.addEventListener('click', async () => {
        // Manual trigger check
        chrome.runtime.sendMessage({ action: "check_schedule_now" });
        window.close(); // Close popup to let notification handle it
    });
});