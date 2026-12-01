import { Keyboard, Play, Settings, X } from 'lucide-react';
import { useStudyBoard } from '../store';

export default function SettingsDialog() {
  const open = useStudyBoard((s) => s.settingsOpen);
  const close = useStudyBoard((s) => s.closeSettings);
  const autoSeen = useStudyBoard((s) => s.autoSeen);
  const setAutoSeen = useStudyBoard((s) => s.setAutoSeen);

  if (!open) return null;

  return (
    <div className="modal-backdrop" onMouseDown={close}>
      <section className="settings-dialog" onMouseDown={(event) => event.stopPropagation()}>
        <header className="settings-dialog-head">
          <span className="settings-dialog-icon"><Settings size={17} /></span>
          <div>
            <h2>Ajustes</h2>
            <p>Preferencias de reproducción y atajos.</p>
          </div>
          <button className="icon-btn tiny" onClick={close} title="Cerrar">
            <X size={15} />
          </button>
        </header>

        <div className="settings-dialog-body">
          <section className="settings-section">
            <h3><Play size={14} /> Reproducción</h3>
            <label className="settings-check">
              <input
                type="checkbox"
                checked={autoSeen}
                onChange={(event) => setAutoSeen(event.target.checked)}
              />
              <span>
                <strong>Marcar como visto automáticamente</strong>
                <small>Se marca al reproducir el video. Abrir solo la transcripción no lo marca.</small>
              </span>
            </label>
          </section>

          <section className="settings-section">
            <h3><Keyboard size={14} /> Atajos del visor</h3>
            <div className="settings-shortcuts">
              <span><kbd>←</kbd><kbd>→</kbd> Retroceder / avanzar 10 segundos</span>
              <span><kbd>Alt</kbd> + <kbd>←</kbd><kbd>→</kbd> Video anterior / siguiente</span>
            </div>
          </section>
        </div>

        <footer className="settings-dialog-foot">
          <button className="btn btn-primary" onClick={close}>Listo</button>
        </footer>
      </section>
    </div>
  );
}
