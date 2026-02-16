// Declaraciones globales para funciones del loader
interface Window {
    hideLoader?: () => void;
    showLoader?: () => void;
    loaderTimeout?: number | null;
}
