import { ChangeDetectionStrategy } from '@angular/core';
import { Component } from '@angular/core';
import { signal } from '@angular/core';
import { RouterOutlet } from '@angular/router';

@Component({
  selector: 'lev-root',
  standalone: true,
  imports: [RouterOutlet],
  templateUrl: './app.component.html',
  styleUrl: './app.component.scss',
  changeDetection: ChangeDetectionStrategy.OnPush
})
export class AppComponent {
  protected readonly status = signal('Engine Healthy');
}
