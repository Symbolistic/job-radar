// 🔧 Configuration
const SERVER_URL = 'http://localhost:5000/new-job/linkedin'; // Your local server endpoint
let seenJobs = new Set(); // Track job IDs already seen to prevent duplicates

// 🕒 Format timestamp for when job is scraped
function formatTimestamp() {
    const now = new Date();
    return now.toLocaleString('en-US', {
        timeZone: 'America/New_York',
        hour12: true,
    });
}

// 📡 Scan the LinkedIn job cards for new postings
function checkForNewJobs() {
    const jobs = document.querySelectorAll('.job-card-container');

    jobs.forEach((job) => {
        const jobId = job.getAttribute('data-job-id');
        if (!jobId || seenJobs.has(jobId)) return; // Skip duplicates

        seenJobs.add(jobId);

        // Extract job details
        const title =
            job
                .querySelector('.job-card-container__link')
                ?.getAttribute('aria-label')
                ?.trim() || 'Untitled';
        const company =
            job
                .querySelector('.artdeco-entity-lockup__subtitle span')
                ?.innerText.trim() || 'Unknown';
        const linkEl = job.querySelector('a.job-card-container__link');
        const link = linkEl
            ? `https://www.linkedin.com${linkEl.getAttribute('href')}`
            : window.location.href;
        const timestamp = formatTimestamp();

        const jobData = { id: jobId, title, company, url: link, timestamp };

        // 📨 Send job to local backend server
        fetch(SERVER_URL, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(jobData),
        })
            .then((res) => res.text())
            .then((text) => console.log('📡 Sent to server:', text))
            .catch((err) =>
                console.error('❌ Failed to send job to server:', err)
            );

        console.log('🆕 Job found:', title, 'at', company);
    });

    console.log('✅ Scan complete. Total jobs seen:', seenJobs.size);
}

// 🔁 Auto-refresh page every 28–35 minutes
function autoReload() {
    const min = 2;
    const max = 4;
    const delay =
        Math.floor(Math.random() * (max - min) * 60 * 1000) + min * 60 * 1000;
    console.log(`⏱ Next refresh in ${(delay / 60000).toFixed(1)} min`);
    setTimeout(() => location.reload(), delay);
}

// ⏳ Wait until jobs are loaded before running main logic
function waitForJobsThenRun() {
    const interval = setInterval(() => {
        if (document.querySelector('.job-card-container')) {
            clearInterval(interval);
            checkForNewJobs(); // 🧠 Main scraping logic
            autoReload(); // ⏱ Start auto-refresh cycle
        }
    }, 1000); // Check every second
}

// 🚀 Kickoff script when page is ready
window.addEventListener('load', () => {
    console.log('🚀 LinkedIn Job Radar Extension Loaded');
    waitForJobsThenRun();
});
