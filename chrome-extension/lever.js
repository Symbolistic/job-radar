// 🕒 Format timestamp for when job is scraped
function formatTimestamp() {
    const now = new Date();
    return now.toLocaleString('en-US', {
        timeZone: 'America/New_York',
        hour12: true,
    });
}

// Google Query - site:jobs.lever.co ("software engineer" OR "frontend" OR "backend" OR "full stack") ("new york" OR ny OR nyc OR remote OR "work from home")
(function () {
    const isGoogleSearch =
        window.location.hostname.includes('google.com') &&
        window.location.pathname.includes('/search');
    const query = new URLSearchParams(window.location.search).get('q') || '';
    const isGreenhouseQuery = query.includes('jobs.lever.co');

    if (!isGoogleSearch || !isGreenhouseQuery) return;

    function scrapeAndSendJobs() {
        const results = [...document.querySelectorAll('a')];

        const jobs = results
            .filter((el) => {
                const href = el.href.toLowerCase();
                const text = el.innerText.toLowerCase();
                return (
                    href.includes('jobs.lever.co') &&
                    /(software|frontend|backend|engineer|full[\s\-]?stack)/.test(
                        text
                    )
                );
            })
            .map((el) => {
                const titleEl = el.querySelector('h3');
                const title = titleEl ? titleEl.innerText.trim() : null;
                const url = el.href.trim();

                const urlParts = url.split('/');
                const id = urlParts[urlParts.length - 2]; // second-to-last segment for job id

                const company = url.split('/')[3]; // jobs.lever.co/company-name/...
                const timestamp = formatTimestamp();

                return { id, title, company, url, timestamp };
            })
            .filter((job) => job.title && job.url); // remove nulls

        if (jobs.length === 0) return;

        jobs.forEach((job) => {
            console.log('[📦] Sending clean job:', job);

            fetch('http://localhost:5000/new-job/lever', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(job),
            }).catch((err) => console.error('Failed to send job:', err));
        });
    }

    scrapeAndSendJobs();

    function getRandomMinutes(min = 40, max = 45) {
        return Math.floor(Math.random() * (max - min + 1)) + min;
    }

    setInterval(() => {
        location.reload();
    }, getRandomMinutes() * 60 * 1000);
})();
