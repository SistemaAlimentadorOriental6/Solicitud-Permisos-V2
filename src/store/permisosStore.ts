import { createStore } from 'zustand/vanilla';
import { persist, createJSONStorage } from 'zustand/middleware';

interface PermisoState {
    tipoNovedad: string;
    hora: string;
    fechaSeleccionada: string | null;
    descripcion: string;

    // Acciones
    setTipoNovedad: (tipo: string) => void;
    setHora: (hora: string) => void;
    setFechaSeleccionada: (fecha: string) => void;
    setDescripcion: (desc: string) => void;
    resetForm: () => void;
}

export const usePermisosStore = createStore<PermisoState>()(
    persist(
        (set) => ({
            tipoNovedad: '',
            hora: '',
            fechaSeleccionada: null,
            descripcion: '',

            setTipoNovedad: (tipo) => set({ tipoNovedad: tipo }),
            setHora: (hora) => set({ hora }),
            setFechaSeleccionada: (fecha) => set({ fechaSeleccionada: fecha }),
            setDescripcion: (descripcion) => set({ descripcion }),
            resetForm: () => set({
                tipoNovedad: '',
                hora: '',
                fechaSeleccionada: null,
                descripcion: ''
            }),
        }),
        {
            name: 'solicitud-permiso-storage',
            storage: createJSONStorage(() => localStorage),
        }
    )
);
