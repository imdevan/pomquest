const stage = process.env.NODE_ENV || "dev"
const isProduction = stage === "production"

export default {
  url: isProduction ? "https://devan.gg" : "http://localhost:4321",
  basePath: isProduction ? "" : "/",
  github: "https://github.com/imdevan/pomquest/",
  githubDocs: "https://github.com/imdevan/pomquest/",
  title: "pomquest",
  description: "Pomodoro quest. Idel, oregon-trail-like, rougelite",
}
