import {test,expect} from "@playwright/test";
for(const theme of ["light","dark"]){
 test("inventory search and project filter in "+theme,async({page})=>{
  await page.emulateMedia({colorScheme:theme});await page.goto("/");
  await expect(page.getByRole("link")).toHaveCount(6);
  await page.screenshot({path:"../docs/screenshots/inventory-"+theme+".png"});
  await page.getByLabel("Find application").fill("payment");await expect(page.getByRole("link")).toHaveCount(1);
  await page.getByRole("combobox",{name:"Project",exact:true}).selectOption("platform");
  await expect(page.getByText("No matching resources.")).toBeVisible();
  await page.getByRole("button",{name:"Refresh"}).click();
  await expect(page.getByText("No matching resources.")).toBeVisible();
 });
}

