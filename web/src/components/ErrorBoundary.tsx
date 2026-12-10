import { Component, type ErrorInfo, type ReactNode } from "react";

export class ErrorBoundary extends Component<{ children: ReactNode }, { error: Error | null }> {
  state = { error: null as Error | null };

  static getDerivedStateFromError(error: Error) {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="crash-screen">
          <div>
            <h1>something broke</h1>
            <p>{this.state.error.message}</p>
            <button className="btn btn-primary" onClick={() => window.location.reload()}>
              reload
            </button>
          </div>
        </div>
      );
    }
    return this.props.children;
  }
}
