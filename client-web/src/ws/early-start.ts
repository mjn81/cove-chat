// Imported first by main.tsx so it runs before the rest of the app is evaluated (ES modules run in import order).
import { startEarlyConnect } from './early';

startEarlyConnect();
