import { startApp } from "./app";
import { fetchCensus } from "./census";

const root = document.getElementById("app");
if (root === null) {
  throw new Error("Element #app is missing");
}
void startApp(root, fetchCensus);
