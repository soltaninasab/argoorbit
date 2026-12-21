import {defineConfig} from "@playwright/test";
export default defineConfig({testDir:"./browser",use:{baseURL:"http://127.0.0.1:4173",launchOptions:{executablePath:process.env.CHROMIUM_PATH}},webServer:{command:"node preview/server.mjs",url:"http://127.0.0.1:4173",reuseExistingServer:false}});
