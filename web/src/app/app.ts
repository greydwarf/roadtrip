import { HttpClient } from '@angular/common/http';
import { Component, OnInit } from '@angular/core';
import { FormsModule } from '@angular/forms';

interface Trip { id: string; name: string; }
interface CurrentUser { email: string; name: string; }

@Component({
  imports: [FormsModule],
  selector: 'app-root',
  templateUrl: './app.html',
  styleUrl: './app.css'
})
export class App implements OnInit {
  user: CurrentUser | null = null;
  trips: Trip[] = [];
  tripName = '';
  error = '';
  saving = false;

  constructor(private readonly http: HttpClient) {}

  ngOnInit(): void {
    this.http.get<{user: CurrentUser}>('/api/me').subscribe({
      next: result => { this.user = result.user; this.loadTrips(); },
      error: () => { this.user = null; },
    });
  }

  signIn(): void { window.location.assign('/api/auth/google'); }

  createTrip(event: Event): void {
    event.preventDefault();
    this.error = '';
    this.saving = true;
    this.http.post<{trip: Trip}>('/api/trips', {name: this.tripName}).subscribe({
      next: result => { this.trips = [result.trip, ...this.trips]; this.tripName = ''; this.saving = false; },
      error: () => { this.error = 'We could not create that trip. Please try again.'; this.saving = false; },
    });
  }

  signOut(): void {
    this.http.post('/api/auth/logout', {}).subscribe(() => { this.user = null; this.trips = []; });
  }

  private loadTrips(): void {
    this.http.get<{trips: Trip[]}>('/api/trips').subscribe({next: result => this.trips = result.trips});
  }
}
