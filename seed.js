const actions = ["click", "scroll", "hover", "submit", "navigate"];
const elements = ["button", "link", "form", "div", "input"];
const users = ["user_1", "user_2", "user_3", "user_4", "user_5", "user_6", "user_7"];

async function seed() {
  console.log("Seeding started...");
  let count = 0;
  for (let i = 0; i < 500; i++) {
    const action = actions[Math.floor(Math.random() * actions.length)];
    const element = elements[Math.floor(Math.random() * elements.length)];
    const user = users[Math.floor(Math.random() * users.length)];
    const duration = Math.random() * 100;
    
    // stale data: random time in the last 7 days
    const timestamp = new Date(Date.now() - Math.floor(Math.random() * 7 * 24 * 60 * 60 * 1000)).toISOString();
    
    try {
      const res = await fetch("http://localhost:8080/event", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          user_id: user,
          action: action,
          element: element,
          duration: duration,
          timestamp: timestamp
        })
      });
      if (res.ok) count++;
      else console.log("Failed", await res.text());
    } catch (e) {
      console.log("Error", e.message);
    }
  }
  console.log(`Seeding finished. Inserted ${count} events.`);
}
seed();
